package reading

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/shanglihong/wasteland/backend/src/common/apperr"
	domainbook "github.com/shanglihong/wasteland/backend/src/domain/reading/book"
	domainuser "github.com/shanglihong/wasteland/backend/src/domain/user"
	"github.com/shanglihong/wasteland/backend/src/utils"
)

const (
	maxProgressUserIDLen      = 64
	defaultPerUserSyncTimeout = 30 * time.Second
)

// ProgressOptions 定义个人阅读进度应用服务的运行参数。
type ProgressOptions struct {
	MaxItems        int
	BookConcurrency int
	UserConcurrency int
	PerUserTimeout  time.Duration
}

func (o ProgressOptions) withDefaults() ProgressOptions {
	if o.MaxItems <= 0 {
		o.MaxItems = 5
	}
	if o.BookConcurrency <= 0 {
		o.BookConcurrency = 3
	}
	if o.UserConcurrency <= 0 {
		o.UserConcurrency = 2
	}
	if o.PerUserTimeout <= 0 {
		o.PerUserTimeout = defaultPerUserSyncTimeout
	}
	return o
}

// ProgressService 定义面向驱动层（API / Schedulers）的个人阅读进度应用服务接口。
type ProgressService interface {
	GetProgressSnapshot(ctx context.Context, req GetProgressRequest) (ProgressSnapshotResponse, error)
	RefreshProgressSnapshots(ctx context.Context, req RefreshProgressRequest) (RefreshProgressResponse, error)
}

type progressService struct {
	userDomain      domainuser.DomainService
	shelfDomain     domainbook.ShelfDomainService
	progressFetcher domainbook.WeReadBookProgressFetcher
	opts            ProgressOptions
	logger          *slog.Logger
	now             func() time.Time
	refreshGate     utils.ExclusiveKeyGate
}

// NewProgressService 创建个人阅读进度应用服务（纯书架表驱动，不依赖 Redis 进度快照）。
func NewProgressService(
	userDomain domainuser.DomainService,
	shelfDomain domainbook.ShelfDomainService,
	progressFetcher domainbook.WeReadBookProgressFetcher,
	opts ProgressOptions,
	logger *slog.Logger,
) (ProgressService, error) {
	if userDomain == nil || shelfDomain == nil || progressFetcher == nil {
		return nil, errors.New("reading progress service dependencies must not be nil")
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &progressService{
		userDomain:      userDomain,
		shelfDomain:     shelfDomain,
		progressFetcher: progressFetcher,
		opts:            opts.withDefaults(),
		logger:          logger,
		now:             func() time.Time { return time.Now().UTC() },
	}, nil
}

// GetProgressSnapshot 严格只读：直接从 MySQL reading_books 查询当前用户处于在读状态的书架书籍（最多 5 本）。
// 活跃用户与微信读书绑定状态由外层 Session + RequireWeReadBinding 中间件统一保障。
func (s *progressService) GetProgressSnapshot(ctx context.Context, _ GetProgressRequest) (ProgressSnapshotResponse, error) {
	userID, err := requireSessionUserID(ctx)
	if err != nil {
		return ProgressSnapshotResponse{}, err
	}

	books, err := s.shelfDomain.ListReadingBooksForProgress(ctx, userID, s.opts.MaxItems)
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to list reading shelf books for progress", slog.String("user_id", userID), slog.String("error", err.Error()))
		return ProgressSnapshotResponse{}, apperr.Of(apperr.KindReadingProgressServiceFailed, err)
	}

	items := make([]ProgressItemDTO, 0, len(books))
	var latestUpdatedAt time.Time
	for _, b := range books {
		if b.UpdatedAt.After(latestUpdatedAt) {
			latestUpdatedAt = b.UpdatedAt
		}
		item := domainbook.NewProgressItemFromShelfBook(b)
		dto := ProgressItemDTO{
			BookID:       item.BookID,
			SourceBookID: item.SourceBookID,
			Title:        item.Title,
			Author:       item.Author,
			Progress:     item.Progress,
			URL:          item.URL,
		}
		if !domainbook.IsZeroLastReadAt(item.LastReadAt) {
			dto.LastReadAt = item.LastReadAt.UTC().Format(time.RFC3339)
		}
		items = append(items, dto)
	}

	var updatedAt string
	if !latestUpdatedAt.IsZero() {
		updatedAt = latestUpdatedAt.UTC().Format(time.RFC3339)
	}
	return ProgressSnapshotResponse{
		UpdatedAt: updatedAt,
		Items:     items,
	}, nil
}

type userRefreshOutcome int

const (
	userRefreshSucceeded userRefreshOutcome = iota
	userRefreshKeyInvalid
	userRefreshFailed
)

// RefreshProgressSnapshots 供定时任务触发刷新所有在读书架书籍的微信读书进度（已完成书籍不同步）。
func (s *progressService) RefreshProgressSnapshots(ctx context.Context, req RefreshProgressRequest) (RefreshProgressResponse, error) {
	if targetID := strings.TrimSpace(req.UserID); targetID != "" {
		if !utils.IsStrictToken(targetID, maxProgressUserIDLen) {
			return RefreshProgressResponse{}, apperr.Of(apperr.KindInvalidParams, nil)
		}
		return s.refreshSingleUser(ctx, targetID)
	}
	return s.refreshAllActiveUsers(ctx)
}

func (s *progressService) refreshSingleUser(ctx context.Context, userID string) (RefreshProgressResponse, error) {
	release, ok := s.refreshGate.TryLockKey(userID)
	if !ok {
		return RefreshProgressResponse{}, apperr.Of(apperr.KindReadingProgressRefreshInProgress, nil)
	}
	defer release()

	u, err := s.userDomain.GetActiveByUserID(ctx, userID)
	if err != nil {
		if isInactiveOrMissingUser(err) {
			return RefreshProgressResponse{}, apperr.Of(apperr.KindUserNotFound, err)
		}
		s.logger.ErrorContext(ctx, "failed to query target user for reading progress refresh", slog.String("user_id", userID), slog.String("error", err.Error()))
		return RefreshProgressResponse{}, apperr.Of(apperr.KindReadingProgressRefreshFailed, err)
	}
	cred, bound := u.Credential(domainuser.CredentialProviderWeRead)
	if !bound {
		return RefreshProgressResponse{}, apperr.Of(apperr.KindReadingWeReadUnbound, nil)
	}
	if strings.TrimSpace(cred.Secret) == "" {
		s.logger.WarnContext(ctx, "cannot refresh single user progress due to undecryptable credential", slog.String("user_id", u.UserID))
		return RefreshProgressResponse{}, apperr.Of(apperr.KindReadingProgressRefreshFailed, nil)
	}

	outcome := s.syncUserProgress(ctx, u.UserID, cred.Secret)
	if err := ctx.Err(); err != nil {
		return RefreshProgressResponse{}, apperr.Of(apperr.KindReadingProgressRefreshFailed, err)
	}
	return summarizeRefreshOutcomes([]userRefreshOutcome{outcome}, s.now()), nil
}

func (s *progressService) refreshAllActiveUsers(ctx context.Context) (RefreshProgressResponse, error) {
	release, ok := s.refreshGate.TryLockAll()
	if !ok {
		return RefreshProgressResponse{}, apperr.Of(apperr.KindReadingProgressRefreshInProgress, nil)
	}
	defer release()

	creds, err := s.userDomain.ListActiveCredentialsByProvider(ctx, domainuser.CredentialProviderWeRead)
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to list active weread credentials", slog.String("error", err.Error()))
		return RefreshProgressResponse{}, apperr.Of(apperr.KindReadingProgressRefreshFailed, err)
	}
	if len(creds) == 0 {
		return summarizeRefreshOutcomes(nil, s.now()), nil
	}

	outcomes := utils.ParallelMap(ctx, creds, s.opts.UserConcurrency, func(ctx context.Context, c domainuser.Credential) userRefreshOutcome {
		if strings.TrimSpace(c.Secret) == "" {
			s.logger.WarnContext(ctx, "skipping progress refresh due to undecryptable credential", slog.String("user_id", c.UserID))
			return userRefreshFailed
		}
		return s.syncUserProgress(ctx, c.UserID, c.Secret)
	})
	if err := ctx.Err(); err != nil {
		return RefreshProgressResponse{}, apperr.Of(apperr.KindReadingProgressRefreshFailed, err)
	}

	resp := summarizeRefreshOutcomes(outcomes, s.now())
	s.logger.InfoContext(ctx, "reading shelf progress refreshed",
		slog.Int("total", resp.TotalUsers), slog.Int("ok", resp.SucceededUsers),
		slog.Int("key_invalid", resp.KeyInvalidUsers), slog.Int("failed", resp.FailedUsers),
	)
	return resp, nil
}

func (s *progressService) syncUserProgress(ctx context.Context, userID, apiKey string) userRefreshOutcome {
	userCtx, cancel := context.WithTimeout(ctx, s.opts.PerUserTimeout)
	defer cancel()

	now := s.now()

	readingBooks, err := s.shelfDomain.ListReadingBooksForProgress(userCtx, userID, 0)
	if err != nil {
		s.logger.ErrorContext(userCtx, "failed to load reading shelf books for sync", slog.String("user_id", userID), slog.String("error", err.Error()))
		return userRefreshFailed
	}
	if len(readingBooks) == 0 {
		return userRefreshSucceeded
	}

	updates, outcome := s.fetchShelfBooksProgress(userCtx, userID, apiKey, readingBooks, now)
	if outcome != userRefreshSucceeded {
		return outcome
	}

	if len(updates) > 0 {
		if err := s.shelfDomain.BatchUpdateWeReadProgress(userCtx, userID, updates); err != nil {
			s.logger.ErrorContext(userCtx, "failed to batch update shelf books weread progress", slog.String("user_id", userID), slog.String("error", err.Error()))
			return userRefreshFailed
		}
	}
	return userRefreshSucceeded
}

func (s *progressService) fetchShelfBooksProgress(
	ctx context.Context,
	userID, apiKey string,
	books []domainbook.ShelfBook,
	now time.Time,
) ([]domainbook.ShelfBookProgressUpdate, userRefreshOutcome) {
	type fetchResult struct {
		update      domainbook.ShelfBookProgressUpdate
		hasUpdate   bool
		skipped     bool
		keyRejected bool
		failed      bool
	}

	bookCtx, cancelBooks := context.WithCancel(ctx)
	defer cancelBooks()

	results := utils.ParallelMap(bookCtx, books, s.opts.BookConcurrency, func(fetchCtx context.Context, b domainbook.ShelfBook) fetchResult {
		prog, err := s.progressFetcher.FetchBookProgress(fetchCtx, apiKey, b.SourceBookID)
		if err != nil {
			if errors.Is(err, domainbook.ErrProgressWeReadKeyRejected) {
				cancelBooks()
				return fetchResult{keyRejected: true}
			}
			if bookCtx.Err() == nil {
				s.logger.WarnContext(ctx, "failed to fetch single shelf book progress",
					slog.String("user_id", userID),
					slog.String("book_id", b.BookID),
					slog.String("source_book_id", b.SourceBookID),
					slog.String("error", err.Error()),
				)
			}
			return fetchResult{failed: true}
		}
		bookCopy := b
		upd, changed := bookCopy.ApplyWeReadProgress(prog, now)
		if !changed {
			return fetchResult{skipped: true}
		}
		return fetchResult{
			update:    upd,
			hasUpdate: true,
		}
	})

	updates := make([]domainbook.ShelfBookProgressUpdate, 0, len(books))
	fetchFailed := 0
	fetchSkipped := 0
	for _, res := range results {
		if res.keyRejected {
			return nil, userRefreshKeyInvalid
		}
		if res.failed {
			fetchFailed++
		} else if res.skipped {
			fetchSkipped++
		} else if res.hasUpdate {
			updates = append(updates, res.update)
		}
	}
	if ctx.Err() != nil || (len(updates) == 0 && fetchSkipped == 0 && fetchFailed > 0) {
		return nil, userRefreshFailed
	}
	return updates, userRefreshSucceeded
}

func isInactiveOrMissingUser(err error) bool {
	return errors.Is(err, domainuser.ErrUserNotFound) ||
		errors.Is(err, domainuser.ErrInvalidUser) ||
		errors.Is(err, domainuser.ErrUserDisabled)
}

func summarizeRefreshOutcomes(outcomes []userRefreshOutcome, now time.Time) RefreshProgressResponse {
	resp := RefreshProgressResponse{
		UpdatedAt:  now.UTC().Format(time.RFC3339),
		TotalUsers: len(outcomes),
	}
	for _, o := range outcomes {
		switch o {
		case userRefreshSucceeded:
			resp.SucceededUsers++
		case userRefreshKeyInvalid:
			resp.KeyInvalidUsers++
		default:
			resp.FailedUsers++
		}
	}
	return resp
}
