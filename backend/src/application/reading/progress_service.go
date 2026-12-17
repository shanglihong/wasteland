package reading

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/shanglihong/wasteland/backend/src/common/apperr"
	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
	domainreading "github.com/shanglihong/wasteland/backend/src/domain/reading"
	domainuser "github.com/shanglihong/wasteland/backend/src/domain/user"
	"github.com/shanglihong/wasteland/backend/src/utils"
)

const (
	maxProgressUserIDLen      = 64
	defaultPerUserSyncTimeout = 30 * time.Second
)

// ProgressOptions 定义个人阅读进度应用服务的运行参数。
type ProgressOptions struct {
	ActiveWindowDays int
	MaxItems         int
	CandidateLimit   int
	SnapshotTTL      time.Duration
	BookConcurrency  int
	UserConcurrency  int
	PerUserTimeout   time.Duration
}

func (o ProgressOptions) withDefaults() ProgressOptions {
	if o.ActiveWindowDays <= 0 {
		o.ActiveWindowDays = 30
	}
	if o.MaxItems <= 0 {
		o.MaxItems = 5
	}
	if o.CandidateLimit < o.MaxItems {
		o.CandidateLimit = max(10, o.MaxItems)
	}
	if o.SnapshotTTL <= 0 {
		o.SnapshotTTL = 72 * time.Hour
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
	userDomain  domainuser.DomainService
	domainSvc   domainreading.ProgressDomainService
	fetcher     domainreading.ProgressFetcher
	opts        ProgressOptions
	logger      *slog.Logger
	now         func() time.Time
	refreshGate utils.ExclusiveKeyGate
}

// NewProgressService 创建个人阅读进度应用服务（仅依赖领域服务与抓取端口，不直接接触底层存储）。
func NewProgressService(
	userDomain domainuser.DomainService,
	domainSvc domainreading.ProgressDomainService,
	fetcher domainreading.ProgressFetcher,
	opts ProgressOptions,
	logger *slog.Logger,
) (ProgressService, error) {
	if userDomain == nil || domainSvc == nil || fetcher == nil {
		return nil, errors.New("reading progress service dependencies must not be nil")
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &progressService{
		userDomain: userDomain,
		domainSvc:  domainSvc,
		fetcher:    fetcher,
		opts:       opts.withDefaults(),
		logger:     logger,
		now:        func() time.Time { return time.Now().UTC() },
	}, nil
}

// GetProgressSnapshot 严格只读：校验当前登录用户有效且已绑定微信读书，仅从领域服务读取进度快照，绝不穿透上游。
func (s *progressService) GetProgressSnapshot(ctx context.Context, _ GetProgressRequest) (ProgressSnapshotResponse, error) {
	sess, ok := commonauth.SessionFromContext(ctx)
	if !ok || strings.TrimSpace(sess.UserID) == "" || !sess.Provider.IsValid() {
		return ProgressSnapshotResponse{}, apperr.Of(apperr.KindAuthUnauthorized, nil)
	}

	u, err := s.userDomain.GetActiveByUserID(ctx, sess.UserID)
	if err != nil {
		if isInactiveOrMissingUser(err) {
			return ProgressSnapshotResponse{}, apperr.Of(apperr.KindAuthUnauthorized, err)
		}
		s.logger.ErrorContext(ctx, "failed to load user for reading progress", slog.String("user_id", sess.UserID), slog.String("error", err.Error()))
		return ProgressSnapshotResponse{}, apperr.Of(apperr.KindReadingProgressServiceFailed, err)
	}
	if _, bound := u.Credential(domainuser.CredentialProviderWeRead); !bound {
		return ProgressSnapshotResponse{}, apperr.Of(apperr.KindReadingWeReadUnbound, nil)
	}

	snap, err := s.domainSvc.GetSnapshot(ctx, u.UserID)
	if err != nil {
		if errors.Is(err, domainreading.ErrProgressSnapshotNotFound) {
			return ProgressSnapshotResponse{}, apperr.Of(apperr.KindReadingProgressUnavailable, err)
		}
		s.logger.ErrorContext(ctx, "failed to load reading progress snapshot", slog.String("user_id", u.UserID), slog.String("error", err.Error()))
		return ProgressSnapshotResponse{}, apperr.Of(apperr.KindReadingProgressServiceFailed, err)
	}
	if snap.IsKeyInvalid() {
		return ProgressSnapshotResponse{}, apperr.Of(apperr.KindReadingWeReadKeyInvalid, nil)
	}
	return toProgressSnapshotResponse(snap), nil
}

type userRefreshOutcome int

const (
	userRefreshSucceeded userRefreshOutcome = iota
	userRefreshKeyInvalid
	userRefreshFailed
)

// RefreshProgressSnapshots 供定时任务触发刷新个人阅读进度快照（UserID 为空全量刷新，非空定向刷新）。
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
	s.logger.InfoContext(ctx, "reading progress snapshots refreshed",
		slog.Int("total", resp.TotalUsers), slog.Int("ok", resp.SucceededUsers),
		slog.Int("key_invalid", resp.KeyInvalidUsers), slog.Int("failed", resp.FailedUsers),
	)
	return resp, nil
}

func (s *progressService) syncUserProgress(ctx context.Context, userID, apiKey string) userRefreshOutcome {
	userCtx, cancel := context.WithTimeout(ctx, s.opts.PerUserTimeout)
	defer cancel()

	now := s.now()

	shelfBooks, err := s.fetcher.FetchShelfBooks(userCtx, apiKey)
	if err != nil {
		if errors.Is(err, domainreading.ErrProgressWeReadKeyRejected) {
			return s.persistKeyInvalid(userCtx, userID, now)
		}
		s.logger.WarnContext(userCtx, "failed to fetch weread shelf, preserving previous snapshot", slog.String("user_id", userID), slog.String("error", err.Error()))
		return userRefreshFailed
	}

	candidates := shelfBooks.SelectCandidates(now, s.opts.ActiveWindowDays, s.opts.CandidateLimit)
	progressByBookID, outcome := s.fetchCandidateProgress(userCtx, userID, apiKey, candidates, now)
	if outcome != userRefreshSucceeded {
		return outcome
	}

	snap := s.domainSvc.BuildSnapshot(userID, now, candidates, progressByBookID, s.opts.ActiveWindowDays, s.opts.MaxItems)
	if err := s.domainSvc.SaveSnapshot(userCtx, snap, s.opts.SnapshotTTL); err != nil {
		s.logger.ErrorContext(userCtx, "failed to save reading progress snapshot", slog.String("user_id", userID), slog.String("error", err.Error()))
		return userRefreshFailed
	}
	return userRefreshSucceeded
}

func (s *progressService) fetchCandidateProgress(
	ctx context.Context,
	userID, apiKey string,
	candidates domainreading.RawShelfBooks,
	now time.Time,
) (map[string]domainreading.RawBookProgress, userRefreshOutcome) {
	progressByBookID := make(map[string]domainreading.RawBookProgress, len(candidates))
	if len(candidates) == 0 {
		return progressByBookID, userRefreshSucceeded
	}

	type fetchResult struct {
		bookID      string
		progress    domainreading.RawBookProgress
		keyRejected bool
		failed      bool
	}

	bookCtx, cancelBooks := context.WithCancel(ctx)
	defer cancelBooks()

	results := utils.ParallelMap(bookCtx, candidates, s.opts.BookConcurrency, func(fetchCtx context.Context, b domainreading.RawShelfBook) fetchResult {
		prog, err := s.fetcher.FetchBookProgress(fetchCtx, apiKey, b.BookID)
		if err != nil {
			if errors.Is(err, domainreading.ErrProgressWeReadKeyRejected) {
				cancelBooks()
				return fetchResult{bookID: b.BookID, keyRejected: true}
			}
			if bookCtx.Err() == nil {
				s.logger.WarnContext(ctx, "failed to fetch single book progress", slog.String("user_id", userID), slog.String("book_id", b.BookID), slog.String("error", err.Error()))
			}
			return fetchResult{bookID: b.BookID, failed: true}
		}
		return fetchResult{bookID: b.BookID, progress: prog}
	})

	fetchFailed := 0
	for _, res := range results {
		if res.keyRejected {
			return nil, s.persistKeyInvalid(ctx, userID, now)
		}
		if res.failed {
			fetchFailed++
		} else if res.bookID != "" {
			progressByBookID[res.bookID] = res.progress
		}
	}
	// 上下文取消或全部单书拉取均失败时，绝不覆盖用户既有完整快照。
	if ctx.Err() != nil || (len(progressByBookID) == 0 && fetchFailed > 0) {
		return nil, userRefreshFailed
	}
	return progressByBookID, userRefreshSucceeded
}

func (s *progressService) persistKeyInvalid(ctx context.Context, userID string, now time.Time) userRefreshOutcome {
	if err := s.domainSvc.SaveSnapshot(ctx, domainreading.NewKeyInvalidProgressSnapshot(userID, now), s.opts.SnapshotTTL); err != nil {
		s.logger.ErrorContext(ctx, "failed to save key_invalid progress snapshot", slog.String("user_id", userID), slog.String("error", err.Error()))
		return userRefreshFailed
	}
	return userRefreshKeyInvalid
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

func toProgressSnapshotResponse(snap *domainreading.ProgressSnapshot) ProgressSnapshotResponse {
	items := make([]ProgressItemDTO, 0, len(snap.Items))
	for _, item := range snap.Items {
		items = append(items, ProgressItemDTO{
			BookID:     item.BookID,
			Title:      item.Title,
			Author:     item.Author,
			Progress:   item.Progress,
			LastReadAt: item.LastReadAt.UTC().Format(time.RFC3339),
			URL:        item.URL,
		})
	}
	return ProgressSnapshotResponse{
		UpdatedAt: snap.UpdatedAt.UTC().Format(time.RFC3339),
		Items:     items,
	}
}
