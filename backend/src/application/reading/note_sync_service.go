package reading

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/shanglihong/wasteland/backend/src/common/apperr"
	domainbook "github.com/shanglihong/wasteland/backend/src/domain/reading/book"
	domainnote "github.com/shanglihong/wasteland/backend/src/domain/reading/note"
	domainuser "github.com/shanglihong/wasteland/backend/src/domain/user"
	"github.com/shanglihong/wasteland/backend/src/utils"
)

const (
	maxNoteSyncIDLen               = 64
	defaultNoteSyncUserConcurrency = 2
	defaultNoteSyncBookConcurrency = 2
	defaultNoteSyncPerUserTimeout  = 45 * time.Second
)

// NoteSyncOptions 定义外部笔记同步应用服务的运行参数。
type NoteSyncOptions struct {
	UserConcurrency int
	BookConcurrency int
	PerUserTimeout  time.Duration
}

func (o NoteSyncOptions) withDefaults() NoteSyncOptions {
	if o.UserConcurrency <= 0 {
		o.UserConcurrency = defaultNoteSyncUserConcurrency
	}
	if o.BookConcurrency <= 0 {
		o.BookConcurrency = defaultNoteSyncBookConcurrency
	}
	if o.PerUserTimeout <= 0 {
		o.PerUserTimeout = defaultNoteSyncPerUserTimeout
	}
	return o
}

// NoteSyncService 定义面向驱动层（API / Schedulers）的外部笔记同步应用服务接口。
type NoteSyncService interface {
	SyncBookNotes(ctx context.Context, req SyncBookNotesRequest) (SyncBookNotesResponse, error)
	ScheduledSyncNotes(ctx context.Context, req ScheduledSyncNotesRequest) (ScheduledSyncNotesResponse, error)
}

type noteSyncService struct {
	userDomain     domainuser.DomainService
	shelfDomain    domainbook.ShelfDomainService
	noteSyncDomain domainnote.NoteSyncDomainService
	fetchers       map[domainnote.NoteSource]domainnote.ExternalNoteFetcher
	opts           NoteSyncOptions
	logger         *slog.Logger
	now            func() time.Time
	schedulerGate  utils.ExclusiveKeyGate
	bookGate       utils.ExclusiveKeyGate
}

// NewNoteSyncService 创建外部笔记同步应用服务实例，支持按导入源无侵入扩展多个外部适配器。
func NewNoteSyncService(
	userDomain domainuser.DomainService,
	shelfDomain domainbook.ShelfDomainService,
	noteSyncDomain domainnote.NoteSyncDomainService,
	opts NoteSyncOptions,
	logger *slog.Logger,
	fetchers ...domainnote.ExternalNoteFetcher,
) (NoteSyncService, error) {
	if userDomain == nil || shelfDomain == nil || noteSyncDomain == nil {
		return nil, errors.New("reading note sync service dependencies must not be nil")
	}
	if logger == nil {
		logger = slog.Default()
	}

	registry := make(map[domainnote.NoteSource]domainnote.ExternalNoteFetcher, len(fetchers))
	for _, f := range fetchers {
		if f == nil || f.Source() == "" || f.Source() == domainnote.NoteSourceManual {
			continue
		}
		registry[f.Source()] = f
	}
	if len(registry) == 0 {
		return nil, errors.New("at least one external note fetcher must be registered")
	}

	return &noteSyncService{
		userDomain:     userDomain,
		shelfDomain:    shelfDomain,
		noteSyncDomain: noteSyncDomain,
		fetchers:       registry,
		opts:           opts.withDefaults(),
		logger:         logger,
		now:            func() time.Time { return time.Now().UTC() },
	}, nil
}

// SyncBookNotes 手动同步单本书籍的外部笔记；不受连接器定时开关与书籍完成状态限制。
func (s *noteSyncService) SyncBookNotes(ctx context.Context, req SyncBookNotesRequest) (SyncBookNotesResponse, error) {
	userID, err := requireSessionUserID(ctx)
	if err != nil {
		return SyncBookNotesResponse{}, err
	}

	bookID := strings.TrimSpace(req.BookID)
	if !utils.IsStrictToken(bookID, maxNoteSyncIDLen) {
		return SyncBookNotesResponse{}, apperr.Of(apperr.KindInvalidParams, nil)
	}

	book, err := s.shelfDomain.GetBook(ctx, userID, bookID)
	if err != nil {
		if errors.Is(err, domainbook.ErrBookNotFound) {
			return SyncBookNotesResponse{}, apperr.Of(apperr.KindReadingBookNotFound, err)
		}
		s.logger.ErrorContext(ctx, "failed to load book for manual note sync",
			slog.String("user_id", userID),
			slog.String("book_id", bookID),
			slog.String("error", err.Error()),
		)
		return SyncBookNotesResponse{}, apperr.Of(apperr.KindReadingNotesSyncFailed, err)
	}

	bookSource, err := domainnote.ParseSyncSource(string(book.Source))
	if err != nil {
		return SyncBookNotesResponse{}, apperr.Of(apperr.KindInvalidParams, err)
	}
	source := bookSource
	if rawSource := strings.TrimSpace(req.Source); rawSource != "" {
		parsedSource, parseErr := domainnote.ParseSyncSource(rawSource)
		if parseErr != nil || parsedSource != bookSource {
			return SyncBookNotesResponse{}, apperr.Of(apperr.KindInvalidParams, domainnote.ErrUnsupportedNoteSource)
		}
		source = parsedSource
	}
	fetcher, ok := s.fetchers[source]
	if !ok {
		return SyncBookNotesResponse{}, apperr.Of(apperr.KindInvalidParams, domainnote.ErrUnsupportedNoteSource)
	}

	secret, err := s.resolveUserSourceSecret(ctx, userID, source)
	if err != nil {
		return SyncBookNotesResponse{}, err
	}

	syncCtx, cancel := context.WithTimeout(ctx, s.opts.PerUserTimeout)
	defer cancel()

	result, locked, err := s.syncSingleBookNotes(syncCtx, userID, *book, source, fetcher, secret)
	if locked {
		return SyncBookNotesResponse{}, apperr.Of(apperr.KindReadingNotesSyncInProgress, nil)
	}
	if err != nil {
		return SyncBookNotesResponse{}, s.mapManualSyncError(ctx, userID, bookID, source, err)
	}

	return SyncBookNotesResponse{
		BookID:             book.BookID,
		Source:             source.APISourceName(),
		CreatedCount:       result.CreatedCount,
		SkippedCount:       result.SkippedCount,
		FolderCreatedCount: result.FolderCreatedCount,
		SyncedAt:           result.SyncedAt.UTC().Format(time.RFC3339),
	}, nil
}

type userNoteSyncStatus int

const (
	userNoteSyncSucceeded userNoteSyncStatus = iota
	userNoteSyncSkipped
	userNoteSyncKeyInvalid
	userNoteSyncFailed
)

type userNoteSyncOutcome struct {
	status       userNoteSyncStatus
	createdNotes int
}

// ScheduledSyncNotes 供外部定时任务触发，扫描开启对应导入连接器的活跃用户在读书籍并增量同步笔记。
func (s *noteSyncService) ScheduledSyncNotes(ctx context.Context, req ScheduledSyncNotesRequest) (ScheduledSyncNotesResponse, error) {
	sources, err := s.resolveScheduledSources(req.Source)
	if err != nil {
		return ScheduledSyncNotesResponse{}, apperr.Of(apperr.KindInvalidParams, err)
	}

	if targetUserID := strings.TrimSpace(req.UserID); targetUserID != "" {
		if !utils.IsStrictToken(targetUserID, maxNoteSyncIDLen) {
			return ScheduledSyncNotesResponse{}, apperr.Of(apperr.KindInvalidParams, nil)
		}
		return s.scheduledSyncSingleUser(ctx, targetUserID, sources)
	}
	return s.scheduledSyncAllUsers(ctx, sources)
}

func (s *noteSyncService) scheduledSyncSingleUser(
	ctx context.Context,
	userID string,
	sources []domainnote.NoteSource,
) (ScheduledSyncNotesResponse, error) {
	release, ok := s.schedulerGate.TryLockKey(userID)
	if !ok {
		return ScheduledSyncNotesResponse{}, apperr.Of(apperr.KindReadingNotesSyncInProgress, nil)
	}
	defer release()

	u, err := s.userDomain.GetActiveByUserID(ctx, userID)
	if err != nil {
		if isInactiveOrMissingUser(err) {
			return ScheduledSyncNotesResponse{}, apperr.Of(apperr.KindUserNotFound, err)
		}
		s.logger.ErrorContext(ctx, "failed to load target user for scheduled note sync",
			slog.String("user_id", userID),
			slog.String("error", err.Error()),
		)
		return ScheduledSyncNotesResponse{}, apperr.Of(apperr.KindReadingNotesSyncFailed, err)
	}

	secrets := make(map[domainnote.NoteSource]string, len(sources))
	enabledSources := 0
	for _, src := range sources {
		meta, ok := noteSourceMetaMap[src]
		if !ok {
			continue
		}
		cfg, err := s.userDomain.GetUserConfig(ctx, u.UserID, meta.connectorConfigKey)
		if err != nil {
			s.logger.ErrorContext(ctx, "failed to load note import connector config for target user",
				slog.String("user_id", u.UserID),
				slog.String("config_key", meta.connectorConfigKey),
				slog.String("error", err.Error()),
			)
			return ScheduledSyncNotesResponse{}, apperr.Of(apperr.KindReadingNotesSyncFailed, err)
		}
		if cfg == nil || !cfg.Enabled {
			continue
		}
		enabledSources++

		cred, bound := u.Credential(meta.credentialProvider)
		if !bound || strings.TrimSpace(cred.Secret) == "" {
			if len(sources) == 1 {
				return ScheduledSyncNotesResponse{}, apperr.Of(apperr.KindReadingWeReadUnbound, nil)
			}
			continue
		}
		secrets[src] = cred.Secret
	}
	if enabledSources == 0 {
		return summarizeScheduledNoteSync([]userNoteSyncOutcome{{status: userNoteSyncSkipped}}, s.now()), nil
	}
	if len(secrets) == 0 {
		return ScheduledSyncNotesResponse{}, apperr.Of(apperr.KindReadingWeReadUnbound, nil)
	}

	outcome := s.syncUserReadingBooks(ctx, u.UserID, secrets)
	if err := ctx.Err(); err != nil {
		return ScheduledSyncNotesResponse{}, apperr.Of(apperr.KindReadingNotesSyncFailed, err)
	}
	return summarizeScheduledNoteSync([]userNoteSyncOutcome{outcome}, s.now()), nil
}

func (s *noteSyncService) scheduledSyncAllUsers(
	ctx context.Context,
	sources []domainnote.NoteSource,
) (ScheduledSyncNotesResponse, error) {
	release, ok := s.schedulerGate.TryLockAll()
	if !ok {
		return ScheduledSyncNotesResponse{}, apperr.Of(apperr.KindReadingNotesSyncInProgress, nil)
	}
	defer release()

	userSecrets := make(map[string]map[domainnote.NoteSource]string)

	for _, src := range sources {
		meta, ok := noteSourceMetaMap[src]
		if !ok {
			continue
		}
		enabledUserIDs, err := s.userDomain.ListActiveUserIDsByEnabledConfig(ctx, meta.connectorConfigKey)
		if err != nil {
			s.logger.ErrorContext(ctx, "failed to list users with enabled note import connector",
				slog.String("config_key", meta.connectorConfigKey),
				slog.String("error", err.Error()),
			)
			return ScheduledSyncNotesResponse{}, apperr.Of(apperr.KindReadingNotesSyncFailed, err)
		}
		if len(enabledUserIDs) == 0 {
			continue
		}
		enabledSet := make(map[string]struct{}, len(enabledUserIDs))
		for _, uid := range enabledUserIDs {
			enabledSet[uid] = struct{}{}
		}

		creds, err := s.userDomain.ListActiveCredentialsByProvider(ctx, meta.credentialProvider)
		if err != nil {
			s.logger.ErrorContext(ctx, "failed to list active credentials for note sync",
				slog.String("provider", string(meta.credentialProvider)),
				slog.String("error", err.Error()),
			)
			return ScheduledSyncNotesResponse{}, apperr.Of(apperr.KindReadingNotesSyncFailed, err)
		}
		for _, c := range creds {
			if _, enabled := enabledSet[c.UserID]; !enabled {
				continue
			}
			if strings.TrimSpace(c.Secret) == "" {
				s.logger.WarnContext(ctx, "skipping note sync due to undecryptable credential", slog.String("user_id", c.UserID))
				continue
			}
			if userSecrets[c.UserID] == nil {
				userSecrets[c.UserID] = make(map[domainnote.NoteSource]string)
			}
			userSecrets[c.UserID][src] = c.Secret
		}
	}

	if len(userSecrets) == 0 {
		return summarizeScheduledNoteSync(nil, s.now()), nil
	}

	userIDs := make([]string, 0, len(userSecrets))
	for uid := range userSecrets {
		userIDs = append(userIDs, uid)
	}
	slices.Sort(userIDs)

	outcomes := utils.ParallelMap(ctx, userIDs, s.opts.UserConcurrency, func(runCtx context.Context, uid string) userNoteSyncOutcome {
		return s.syncUserReadingBooks(runCtx, uid, userSecrets[uid])
	})
	if err := ctx.Err(); err != nil {
		return ScheduledSyncNotesResponse{}, apperr.Of(apperr.KindReadingNotesSyncFailed, err)
	}

	resp := summarizeScheduledNoteSync(outcomes, s.now())
	s.logger.InfoContext(ctx, "scheduled reading notes sync completed",
		slog.Int("total_users", resp.TotalUsers),
		slog.Int("synced_users", resp.SyncedUsers),
		slog.Int("skipped_users", resp.SkippedUsers),
		slog.Int("key_invalid_users", resp.KeyInvalidUsers),
		slog.Int("failed_users", resp.FailedUsers),
		slog.Int("created_notes", resp.TotalCreatedNotes),
	)
	return resp, nil
}

func (s *noteSyncService) syncUserReadingBooks(
	ctx context.Context,
	userID string,
	secrets map[domainnote.NoteSource]string,
) userNoteSyncOutcome {
	userCtx, cancel := context.WithTimeout(ctx, s.opts.PerUserTimeout)
	defer cancel()

	readingBooks, err := s.shelfDomain.ListReadingBooksForProgress(userCtx, userID, 0)
	if err != nil {
		s.logger.ErrorContext(userCtx, "failed to load reading books for scheduled note sync",
			slog.String("user_id", userID),
			slog.String("error", err.Error()),
		)
		return userNoteSyncOutcome{status: userNoteSyncFailed}
	}
	if len(readingBooks) == 0 {
		return userNoteSyncOutcome{status: userNoteSyncSkipped}
	}

	type bookSyncTask struct {
		book    domainbook.ShelfBook
		source  domainnote.NoteSource
		fetcher domainnote.ExternalNoteFetcher
		secret  string
	}

	// 定时同步前按源执行书粒度变更探测（如微信读书 /user/notebooks），比对最近笔记时间跳过无变化书籍。
	latestTimesBySource := make(map[domainnote.NoteSource]map[string]time.Time)
	for src, secret := range secrets {
		fetcher, ok := s.fetchers[src]
		if !ok {
			continue
		}
		detector, supportsDetect := fetcher.(domainnote.ExternalNoteChangeDetector)
		if !supportsDetect {
			continue
		}
		times, detectErr := detector.FetchLatestNoteTimes(userCtx, secret)
		if detectErr != nil {
			if errors.Is(detectErr, domainnote.ErrExternalNoteCredentialRejected) {
				return userNoteSyncOutcome{status: userNoteSyncKeyInvalid}
			}
			s.logger.WarnContext(userCtx, "failed to detect external note changes, falling back to full book sync",
				slog.String("user_id", userID),
				slog.String("source", string(src)),
				slog.String("error", detectErr.Error()),
			)
			continue
		}
		latestTimesBySource[src] = times
	}

	tasks := make([]bookSyncTask, 0, len(readingBooks))
	for _, b := range readingBooks {
		src, parseErr := domainnote.ParseSyncSource(string(b.Source))
		if parseErr != nil {
			continue
		}
		fetcher, hasFetcher := s.fetchers[src]
		secret := secrets[src]
		if !hasFetcher || secret == "" {
			continue
		}
		if latestTimes, detected := latestTimesBySource[src]; detected {
			remoteLatestAt, hasNotes := latestTimes[b.SourceBookID]
			if !hasNotes {
				continue
			}
			if !remoteLatestAt.IsZero() {
				localLatestAt, latestErr := s.noteSyncDomain.LatestSyncedNoteTime(userCtx, userID, b.BookID, src)
				if latestErr != nil {
					s.logger.WarnContext(userCtx, "failed to load latest synced note time, falling back to full sync",
						slog.String("user_id", userID),
						slog.String("book_id", b.BookID),
						slog.String("source", string(src)),
						slog.String("error", latestErr.Error()),
					)
				} else if !localLatestAt.IsZero() && !remoteLatestAt.UTC().After(localLatestAt.UTC()) {
					continue
				}
			}
		}
		tasks = append(tasks, bookSyncTask{
			book:    b,
			source:  src,
			fetcher: fetcher,
			secret:  secret,
		})
	}
	if len(tasks) == 0 {
		return userNoteSyncOutcome{status: userNoteSyncSkipped}
	}

	type bookResult struct {
		created     int
		synced      bool
		skipped     bool
		keyRejected bool
		failed      bool
	}

	bookCtx, cancelBooks := context.WithCancel(userCtx)
	defer cancelBooks()

	results := utils.ParallelMap(bookCtx, tasks, s.opts.BookConcurrency, func(runCtx context.Context, t bookSyncTask) bookResult {
		res, locked, syncErr := s.syncSingleBookNotes(runCtx, userID, t.book, t.source, t.fetcher, t.secret)
		if locked {
			return bookResult{skipped: true}
		}
		if syncErr != nil {
			if errors.Is(syncErr, domainnote.ErrExternalNoteCredentialRejected) {
				cancelBooks()
				return bookResult{keyRejected: true}
			}
			if bookCtx.Err() == nil {
				s.logger.WarnContext(runCtx, "failed to sync notes for single reading book",
					slog.String("user_id", userID),
					slog.String("book_id", t.book.BookID),
					slog.String("source", string(t.source)),
					slog.String("error", syncErr.Error()),
				)
			}
			return bookResult{failed: true}
		}
		return bookResult{
			created: res.CreatedCount,
			synced:  true,
		}
	})

	var (
		totalCreated int
		syncedCount  int
		skippedCount int
		failedCount  int
	)
	for _, r := range results {
		if r.keyRejected {
			return userNoteSyncOutcome{status: userNoteSyncKeyInvalid, createdNotes: totalCreated}
		}
		if r.synced {
			syncedCount++
			totalCreated += r.created
		} else if r.skipped {
			skippedCount++
		} else if r.failed {
			failedCount++
		}
	}

	if userCtx.Err() != nil || (syncedCount == 0 && failedCount > 0) {
		return userNoteSyncOutcome{status: userNoteSyncFailed, createdNotes: totalCreated}
	}
	if syncedCount == 0 {
		return userNoteSyncOutcome{status: userNoteSyncSkipped}
	}
	return userNoteSyncOutcome{status: userNoteSyncSucceeded, createdNotes: totalCreated}
}

// syncSingleBookNotes 是手动同步与定时同步共用的单书同步核心流程，共用同一把 userID+bookID+source 防重入锁。
func (s *noteSyncService) syncSingleBookNotes(
	ctx context.Context,
	userID string,
	book domainbook.ShelfBook,
	source domainnote.NoteSource,
	fetcher domainnote.ExternalNoteFetcher,
	secret string,
) (domainnote.NoteSyncResult, bool, error) {
	lockKey := userID + ":" + book.BookID + ":" + string(source)
	release, ok := s.bookGate.TryLockKey(lockKey)
	if !ok {
		return domainnote.NoteSyncResult{}, true, nil
	}
	defer release()

	rawNotes, err := fetcher.FetchBookNotes(ctx, secret, book.SourceBookID)
	if err != nil {
		return domainnote.NoteSyncResult{}, false, err
	}

	result, err := s.noteSyncDomain.SyncBookNotes(ctx, userID, book.BookID, book.URL, source, rawNotes, s.now())
	if err != nil {
		return domainnote.NoteSyncResult{}, false, err
	}
	return result, false, nil
}

func (s *noteSyncService) resolveUserSourceSecret(
	ctx context.Context,
	userID string,
	source domainnote.NoteSource,
) (string, error) {
	meta, ok := noteSourceMetaMap[source]
	if !ok {
		return "", apperr.Of(apperr.KindInvalidParams, domainnote.ErrUnsupportedNoteSource)
	}

	u, err := s.userDomain.GetActiveByUserID(ctx, userID)
	if err != nil {
		if isInactiveOrMissingUser(err) {
			return "", apperr.Of(apperr.KindAuthUnauthorized, err)
		}
		s.logger.ErrorContext(ctx, "failed to load active user for note sync",
			slog.String("user_id", userID),
			slog.String("error", err.Error()),
		)
		return "", apperr.Of(apperr.KindReadingNotesSyncFailed, err)
	}
	cred, bound := u.Credential(meta.credentialProvider)
	if !bound || strings.TrimSpace(cred.Secret) == "" {
		return "", apperr.Of(apperr.KindReadingWeReadUnbound, nil)
	}
	return cred.Secret, nil
}

func (s *noteSyncService) resolveScheduledSources(rawSource string) ([]domainnote.NoteSource, error) {
	trimmed := strings.TrimSpace(rawSource)
	if trimmed != "" {
		src, err := domainnote.ParseSyncSource(trimmed)
		if err != nil {
			return nil, err
		}
		if _, ok := s.fetchers[src]; !ok {
			return nil, domainnote.ErrUnsupportedNoteSource
		}
		return []domainnote.NoteSource{src}, nil
	}

	out := make([]domainnote.NoteSource, 0, len(s.fetchers))
	for src := range s.fetchers {
		out = append(out, src)
	}
	slices.Sort(out)
	return out, nil
}

func (s *noteSyncService) mapManualSyncError(
	ctx context.Context,
	userID string,
	bookID string,
	source domainnote.NoteSource,
	err error,
) error {
	if errors.Is(err, domainnote.ErrExternalNoteCredentialRejected) {
		return apperr.Of(apperr.KindReadingWeReadKeyInvalid, err)
	}
	if errors.Is(err, domainnote.ErrExternalNoteUpstreamUnavailable) {
		s.logger.WarnContext(ctx, "external note upstream unavailable during manual sync",
			slog.String("user_id", userID),
			slog.String("book_id", bookID),
			slog.String("source", string(source)),
			slog.String("error", err.Error()),
		)
		return apperr.Of(apperr.KindReadingWeReadUnavailable, err)
	}
	s.logger.ErrorContext(ctx, "failed to sync book notes",
		slog.String("user_id", userID),
		slog.String("book_id", bookID),
		slog.String("source", string(source)),
		slog.String("error", err.Error()),
	)
	return apperr.Of(apperr.KindReadingNotesSyncFailed, err)
}

type noteSourceMeta struct {
	credentialProvider domainuser.CredentialProvider
	connectorConfigKey string
}

var noteSourceMetaMap = map[domainnote.NoteSource]noteSourceMeta{
	domainnote.NoteSourceWeReadSync: {
		credentialProvider: domainuser.CredentialProviderWeRead,
		connectorConfigKey: configKeyWeReadImport,
	},
}

func summarizeScheduledNoteSync(outcomes []userNoteSyncOutcome, now time.Time) ScheduledSyncNotesResponse {
	resp := ScheduledSyncNotesResponse{
		UpdatedAt:  now.UTC().Format(time.RFC3339),
		TotalUsers: len(outcomes),
	}
	for _, o := range outcomes {
		resp.TotalCreatedNotes += o.createdNotes
		switch o.status {
		case userNoteSyncSucceeded:
			resp.SyncedUsers++
		case userNoteSyncSkipped:
			resp.SkippedUsers++
		case userNoteSyncKeyInvalid:
			resp.KeyInvalidUsers++
		default:
			resp.FailedUsers++
		}
	}
	return resp
}
