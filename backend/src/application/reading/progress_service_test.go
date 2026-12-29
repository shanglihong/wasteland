package reading

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/shanglihong/wasteland/backend/src/common/apperr"
	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
	domainbook "github.com/shanglihong/wasteland/backend/src/domain/reading/book"
	domainuser "github.com/shanglihong/wasteland/backend/src/domain/user"
)

type stubProgressUserDomain struct {
	mu      sync.Mutex
	configs map[string]*domainuser.Config
	getByUserIDFn func(ctx context.Context, userID string) (*domainuser.User, error)
	listCredsFn   func(ctx context.Context, provider domainuser.CredentialProvider) ([]domainuser.Credential, error)
}

func (s *stubProgressUserDomain) GetByUserID(ctx context.Context, userID string) (*domainuser.User, error) {
	if s.getByUserIDFn != nil {
		return s.getByUserIDFn(ctx, userID)
	}
	return nil, domainuser.ErrUserNotFound
}

func (s *stubProgressUserDomain) GetActiveByUserID(ctx context.Context, userID string) (*domainuser.User, error) {
	u, err := s.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !u.IsActive() {
		return nil, domainuser.ErrUserDisabled
	}
	return u, nil
}

func (s *stubProgressUserDomain) GetByIdentity(_ context.Context, _ commonauth.Provider, _ string) (*domainuser.User, error) {
	return nil, domainuser.ErrUserNotFound
}

func (s *stubProgressUserDomain) CreateUser(_ context.Context, _ domainuser.CreateUserInput, _ time.Time) (*domainuser.User, error) {
	return nil, nil
}

func (s *stubProgressUserDomain) IsCredentialCipherConfigured() bool {
	return true
}

func (s *stubProgressUserDomain) BindCredential(_ context.Context, _ string, _ domainuser.CredentialProvider, _ string, _ time.Time) (domainuser.Credential, error) {
	return domainuser.Credential{}, nil
}

func (s *stubProgressUserDomain) UnbindCredential(_ context.Context, _ string, _ domainuser.CredentialProvider) error {
	return nil
}

func (s *stubProgressUserDomain) ListActiveCredentialsByProvider(ctx context.Context, provider domainuser.CredentialProvider) ([]domainuser.Credential, error) {
	if s.listCredsFn != nil {
		return s.listCredsFn(ctx, provider)
	}
	return nil, nil
}

func (s *stubProgressUserDomain) SaveQuickLinks(_ context.Context, _ string, items []domainuser.QuickLink, _ time.Time) ([]domainuser.QuickLink, error) {
	return items, nil
}

func (s *stubProgressUserDomain) ResetQuickLinks(_ context.Context, _ string, _ time.Time) error {
	return nil
}

func (s *stubProgressUserDomain) SaveSearchEngines(_ context.Context, _ string, items []domainuser.SearchEngine, _ time.Time) ([]domainuser.SearchEngine, error) {
	return items, nil
}

func (s *stubProgressUserDomain) ResetSearchEngines(_ context.Context, _ string, _ time.Time) error {
	return nil
}

func (s *stubProgressUserDomain) GetUserConfig(_ context.Context, userID string, configKey string) (*domainuser.Config, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.configs == nil {
		return nil, nil
	}
	cfg, ok := s.configs[userID+":"+configKey]
	if !ok {
		return nil, nil
	}
	cp := *cfg
	return &cp, nil
}

func (s *stubProgressUserDomain) SaveUserConfig(_ context.Context, userID string, configKey string, enabled bool, configJSON json.RawMessage, now time.Time) (*domainuser.Config, error) {
	cfg, err := domainuser.NewConfig(userID, configKey, enabled, configJSON, now)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.configs == nil {
		s.configs = make(map[string]*domainuser.Config)
	}
	cp := *cfg
	s.configs[userID+":"+configKey] = &cp
	return cfg, nil
}

func (s *stubProgressUserDomain) ListActiveUserIDsByEnabledConfig(_ context.Context, _ string) ([]string, error) {
	return nil, nil
}

type stubProgressFetcher struct {
	fetchShelfFn    func(ctx context.Context, apiKey string) (domainbook.RawShelfBooks, error)
	fetchProgressFn func(ctx context.Context, apiKey string, bookID string) (domainbook.RawBookProgress, error)
}

func (f *stubProgressFetcher) FetchShelfBooks(ctx context.Context, apiKey string) (domainbook.RawShelfBooks, error) {
	if f.fetchShelfFn != nil {
		return f.fetchShelfFn(ctx, apiKey)
	}
	return nil, nil
}

func (f *stubProgressFetcher) FetchBookProgress(ctx context.Context, apiKey string, bookID string) (domainbook.RawBookProgress, error) {
	if f.fetchProgressFn != nil {
		return f.fetchProgressFn(ctx, apiKey, bookID)
	}
	return domainbook.RawBookProgress{}, nil
}

func TestProgressService_GetProgressSnapshotDirectlyFromShelf(t *testing.T) {
	now := time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	shelfRepo := newMemShelfRepo()
	fetcherCalled := false

	svc, err := NewProgressService(
		&stubProgressUserDomain{},
		domainbook.NewShelfDomainService(shelfRepo, nil, 3, 7, 50),
		&stubProgressFetcher{
			fetchProgressFn: func(_ context.Context, _ string, _ string) (domainbook.RawBookProgress, error) {
				fetcherCalled = true
				return domainbook.RawBookProgress{}, nil
			},
		},
		ProgressOptions{MaxItems: 5},
		logger,
	)
	if err != nil {
		t.Fatalf("NewProgressService() error: %v", err)
	}

	// 1. 无会话 -> 401
	if _, err := svc.GetProgressSnapshot(context.Background(), GetProgressRequest{}); !apperr.IsKind(err, apperr.KindAuthUnauthorized) {
		t.Fatalf("missing session err=%v, want KindAuthUnauthorized", err)
	}

	// 2. 书架为空 -> 200 OK 空数组且不穿透上游
	ctx := commonauth.WithSession(context.Background(), commonauth.SessionContext{
		SessionID: "s1", UserID: "800001", Provider: commonauth.ProviderFeishu,
	})
	emptyResp, err := svc.GetProgressSnapshot(ctx, GetProgressRequest{})
	if err != nil || len(emptyResp.Items) != 0 || emptyResp.UpdatedAt != "" {
		t.Fatalf("empty shelf GetProgressSnapshot() = (%+v, %v)", emptyResp, err)
	}
	if fetcherCalled {
		t.Fatal("GetProgressSnapshot must never invoke fetcher")
	}

	// 3. 仅返回 shelf_status=reading 的书籍，零值 lastReadAt 省略，updatedAt 取最新更新时间
	_ = shelfRepo.CreateBook(context.Background(), &domainbook.ShelfBook{
		BookID: "bk_1", UserID: "800001", Source: domainbook.BookSourceWeRead, SourceBookID: "w_1",
		Title: "置身事内", Author: "兰小欢", URL: "https://weread.qq.com/w1", ReadingGoal: "目标",
		Progress: 68, LastReadAt: now.Add(-2 * time.Hour),
		SourceStatus: domainbook.BookStatusReading, ShelfStatus: domainbook.BookStatusReading,
		CreatedAt: now.Add(-time.Hour), UpdatedAt: now,
	})
	_ = shelfRepo.CreateBook(context.Background(), &domainbook.ShelfBook{
		BookID: "bk_2", UserID: "800001", Source: domainbook.BookSourceWeRead, SourceBookID: "w_2",
		Title: "新入架未翻开", Author: "作者B", URL: "https://weread.qq.com/w2", ReadingGoal: "目标",
		Progress: 0, LastReadAt: domainbook.ZeroLastReadAt,
		SourceStatus: domainbook.BookStatusReading, ShelfStatus: domainbook.BookStatusReading,
		CreatedAt: now.Add(-2 * time.Hour), UpdatedAt: now.Add(-time.Hour),
	})
	_ = shelfRepo.CreateBook(context.Background(), &domainbook.ShelfBook{
		BookID: "bk_done", UserID: "800001", Source: domainbook.BookSourceWeRead, SourceBookID: "w_3",
		Title: "已完成书", Author: "作者C", URL: "https://weread.qq.com/w3", ReadingGoal: "目标",
		Progress: 80, LastReadAt: now,
		SourceStatus: domainbook.BookStatusReading, ShelfStatus: domainbook.BookStatusFinished,
		CreatedAt: now, UpdatedAt: now.Add(time.Hour),
	})

	resp, err := svc.GetProgressSnapshot(ctx, GetProgressRequest{})
	if err != nil {
		t.Fatalf("GetProgressSnapshot() unexpected error: %v", err)
	}
	if resp.UpdatedAt != now.Format(time.RFC3339) || len(resp.Items) != 2 {
		t.Fatalf("unexpected progress resp: %+v", resp)
	}
	for _, item := range resp.Items {
		if item.BookID == "bk_2" && item.LastReadAt != "" {
			t.Fatalf("expected zero lastReadAt omitted for bk_2, got %q", item.LastReadAt)
		}
		if item.BookID == "bk_done" {
			t.Fatal("finished shelf book should not appear in reading progress")
		}
	}
}

func TestProgressService_RefreshUpdatesReadingBooksAndSkipsEmptyOrFinished(t *testing.T) {
	now := time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	shelfRepo := newMemShelfRepo()

	// u_ok 有 3 本书：在读正常更新、在读但微信读书返回空进度（防清零）、已完成（不同步）
	_ = shelfRepo.CreateBook(context.Background(), &domainbook.ShelfBook{
		BookID: "bk_ok", UserID: "u_ok", Source: domainbook.BookSourceWeRead, SourceBookID: "w_ok",
		Title: "书1", Author: "作者1", URL: "https://weread.qq.com/1", ReadingGoal: "目标",
		Progress: 20, LastReadAt: now.Add(-24 * time.Hour),
		SourceStatus: domainbook.BookStatusReading, ShelfStatus: domainbook.BookStatusReading,
		CreatedAt: now.Add(-48 * time.Hour), UpdatedAt: now.Add(-24 * time.Hour),
	})
	_ = shelfRepo.CreateBook(context.Background(), &domainbook.ShelfBook{
		BookID: "bk_removed_on_weread", UserID: "u_ok", Source: domainbook.BookSourceWeRead, SourceBookID: "w_removed",
		Title: "微信读书已移出书架", Author: "作者R", URL: "https://weread.qq.com/r", ReadingGoal: "目标",
		Progress: 68, LastReadAt: now.Add(-12 * time.Hour),
		SourceStatus: domainbook.BookStatusReading, ShelfStatus: domainbook.BookStatusReading,
		CreatedAt: now.Add(-48 * time.Hour), UpdatedAt: now.Add(-12 * time.Hour),
	})
	_ = shelfRepo.CreateBook(context.Background(), &domainbook.ShelfBook{
		BookID: "bk_finished", UserID: "u_ok", Source: domainbook.BookSourceWeRead, SourceBookID: "w_finished",
		Title: "Wasteland 已完成", Author: "作者F", URL: "https://weread.qq.com/f", ReadingGoal: "目标",
		Progress: 75, LastReadAt: now.Add(-10 * time.Hour),
		SourceStatus: domainbook.BookStatusReading, ShelfStatus: domainbook.BookStatusFinished,
		CreatedAt: now.Add(-48 * time.Hour), UpdatedAt: now.Add(-10 * time.Hour),
	})
	_ = shelfRepo.CreateBook(context.Background(), &domainbook.ShelfBook{
		BookID: "bk_inv", UserID: "u_invalid", Source: domainbook.BookSourceWeRead, SourceBookID: "w_inv",
		Title: "书2", Author: "作者2", URL: "https://weread.qq.com/2", ReadingGoal: "目标",
		Progress: 10, LastReadAt: domainbook.ZeroLastReadAt,
		SourceStatus: domainbook.BookStatusReading, ShelfStatus: domainbook.BookStatusReading,
		CreatedAt: now, UpdatedAt: now,
	})
	_ = shelfRepo.CreateBook(context.Background(), &domainbook.ShelfBook{
		BookID: "bk_fail", UserID: "u_fail", Source: domainbook.BookSourceWeRead, SourceBookID: "w_fail",
		Title: "书3", Author: "作者3", URL: "https://weread.qq.com/3", ReadingGoal: "目标",
		Progress: 50, LastReadAt: now.Add(-12 * time.Hour),
		SourceStatus: domainbook.BookStatusReading, ShelfStatus: domainbook.BookStatusReading,
		CreatedAt: now, UpdatedAt: now,
	})

	uOK, _ := domainuser.NewUser("u_ok", "正常用户", "", "", domainuser.StatusActive, nil, now, now)
	cOK, _ := domainuser.NewCredential("u_ok", domainuser.CredentialProviderWeRead, "enc1", "wrk-••••••••1111", now, now)
	cOK.Secret = "wrk-ok-1111"
	uOK.Credentials = []domainuser.Credential{cOK}

	cInvalid, _ := domainuser.NewCredential("u_invalid", domainuser.CredentialProviderWeRead, "enc2", "wrk-••••••••2222", now, now)
	cInvalid.Secret = "wrk-invalid-2222"

	cFail, _ := domainuser.NewCredential("u_fail", domainuser.CredentialProviderWeRead, "enc3", "wrk-••••••••3333", now, now)
	cFail.Secret = "wrk-fail-3333"

	cEmptyShelf, _ := domainuser.NewCredential("u_empty", domainuser.CredentialProviderWeRead, "enc4", "wrk-••••••••4444", now, now)
	cEmptyShelf.Secret = "wrk-empty-4444"

	finishedFetched := false
	svc, err := NewProgressService(
		&stubProgressUserDomain{
			getByUserIDFn: func(_ context.Context, userID string) (*domainuser.User, error) {
				if userID == "u_ok" {
					return uOK, nil
				}
				return nil, domainuser.ErrUserNotFound
			},
			listCredsFn: func(_ context.Context, _ domainuser.CredentialProvider) ([]domainuser.Credential, error) {
				return []domainuser.Credential{cOK, cInvalid, cFail, cEmptyShelf}, nil
			},
		},
		domainbook.NewShelfDomainService(shelfRepo, nil, 3, 7, 50),
		&stubProgressFetcher{
			fetchProgressFn: func(_ context.Context, apiKey string, bookID string) (domainbook.RawBookProgress, error) {
				if bookID == "w_finished" {
					finishedFetched = true
				}
				switch apiKey {
				case "wrk-ok-1111":
					if bookID == "w_removed" {
						// 模拟微信读书移出书架并清空进度返回空记录
						return domainbook.RawBookProgress{BookID: bookID, Progress: 0}, nil
					}
					return domainbook.RawBookProgress{BookID: bookID, Progress: 100, UpdateTime: now.Add(-10 * time.Minute)}, nil
				case "wrk-invalid-2222":
					return domainbook.RawBookProgress{}, domainbook.ErrProgressWeReadKeyRejected
				default:
					return domainbook.RawBookProgress{}, domainbook.ErrProgressUpstreamUnavailable
				}
			},
		},
		ProgressOptions{MaxItems: 5},
		logger,
	)
	if err != nil {
		t.Fatalf("NewProgressService() error: %v", err)
	}
	svc.(*progressService).now = func() time.Time { return now }

	resp, err := svc.RefreshProgressSnapshots(context.Background(), RefreshProgressRequest{})
	if err != nil {
		t.Fatalf("RefreshProgressSnapshots(all) error: %v", err)
	}
	if resp.TotalUsers != 4 || resp.SucceededUsers != 2 || resp.KeyInvalidUsers != 1 || resp.FailedUsers != 1 {
		t.Fatalf("unexpected refresh stats: %+v", resp)
	}
	if finishedFetched {
		t.Fatal("book with shelf_status=finished must not be fetched during refresh")
	}

	// 验证 u_ok 正常更新且不改 shelf_status
	updatedOK, _ := shelfRepo.GetBookByID(context.Background(), "u_ok", "bk_ok")
	if updatedOK.Progress != 100 || updatedOK.SourceStatus != domainbook.BookStatusFinished || updatedOK.ShelfStatus != domainbook.BookStatusReading {
		t.Fatalf("unexpected u_ok book after sync: %+v", updatedOK)
	}
	// 验证微信读书返回空记录的书：保留原进度 68% 不清零
	removedBook, _ := shelfRepo.GetBookByID(context.Background(), "u_ok", "bk_removed_on_weread")
	if removedBook.Progress != 68 {
		t.Fatalf("expected progress 68 preserved when weread returns empty progress, got %d", removedBook.Progress)
	}
	// 验证 u_fail 保留原进度 50 不被覆盖
	failBook, _ := shelfRepo.GetBookByID(context.Background(), "u_fail", "bk_fail")
	if failBook.Progress != 50 {
		t.Fatalf("expected u_fail progress preserved at 50, got %d", failBook.Progress)
	}

	// 验证并发防重入冲突
	var startOnce sync.Once
	started := make(chan struct{})
	release := make(chan struct{})
	svc.(*progressService).progressFetcher = &stubProgressFetcher{
		fetchProgressFn: func(_ context.Context, _ string, _ string) (domainbook.RawBookProgress, error) {
			startOnce.Do(func() { close(started) })
			<-release
			return domainbook.RawBookProgress{}, errors.New("canceled")
		},
	}
	done := make(chan struct{})
	go func() {
		_, _ = svc.RefreshProgressSnapshots(context.Background(), RefreshProgressRequest{UserID: "u_ok"})
		close(done)
	}()
	<-started
	if _, err := svc.RefreshProgressSnapshots(context.Background(), RefreshProgressRequest{UserID: "u_ok"}); !apperr.IsKind(err, apperr.KindReadingProgressRefreshInProgress) {
		t.Fatalf("concurrent same-user refresh err=%v, want KindReadingProgressRefreshInProgress", err)
	}
	close(release)
	<-done
}
