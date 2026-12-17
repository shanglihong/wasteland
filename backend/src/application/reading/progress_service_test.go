package reading

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/shanglihong/wasteland/backend/src/common/apperr"
	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
	domainreading "github.com/shanglihong/wasteland/backend/src/domain/reading"
	domainuser "github.com/shanglihong/wasteland/backend/src/domain/user"
)

type stubProgressUserDomain struct {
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

type memProgressStore struct {
	mu    sync.RWMutex
	items map[string]*domainreading.ProgressSnapshot
}

func newMemProgressStore() *memProgressStore {
	return &memProgressStore{items: make(map[string]*domainreading.ProgressSnapshot)}
}

func (s *memProgressStore) GetByUserID(_ context.Context, userID string) (*domainreading.ProgressSnapshot, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	snap, ok := s.items[userID]
	if !ok {
		return nil, domainreading.ErrProgressSnapshotNotFound
	}
	return snap, nil
}

func (s *memProgressStore) Save(_ context.Context, snapshot *domainreading.ProgressSnapshot, _ time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[snapshot.UserID] = snapshot
	return nil
}

func (s *memProgressStore) DeleteByUserID(_ context.Context, userID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.items, userID)
	return nil
}

type stubProgressFetcher struct {
	fetchShelfFn    func(ctx context.Context, apiKey string) (domainreading.RawShelfBooks, error)
	fetchProgressFn func(ctx context.Context, apiKey string, bookID string) (domainreading.RawBookProgress, error)
}

func (f *stubProgressFetcher) FetchShelfBooks(ctx context.Context, apiKey string) (domainreading.RawShelfBooks, error) {
	if f.fetchShelfFn != nil {
		return f.fetchShelfFn(ctx, apiKey)
	}
	return nil, nil
}

func (f *stubProgressFetcher) FetchBookProgress(ctx context.Context, apiKey string, bookID string) (domainreading.RawBookProgress, error) {
	if f.fetchProgressFn != nil {
		return f.fetchProgressFn(ctx, apiKey, bookID)
	}
	return domainreading.RawBookProgress{}, nil
}

func TestProgressService_GetProgressSnapshotReadOnlyCases(t *testing.T) {
	now := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	boundUser, _ := domainuser.NewUser("800001", "张三", "", "", domainuser.StatusActive, nil, now, now)
	cred, _ := domainuser.NewCredential("800001", domainuser.CredentialProviderWeRead, "enc", "wrk-••••••••1234", now, now)
	cred.Secret = "wrk-user1-secret"
	boundUser.Credentials = []domainuser.Credential{cred}

	unboundUser, _ := domainuser.NewUser("800002", "李四", "", "", domainuser.StatusActive, nil, now, now)
	disabledUser, _ := domainuser.NewUser("800003", "禁用", "", "", domainuser.StatusDisabled, nil, now, now)

	store := newMemProgressStore()
	fetcherCalled := false
	svc, err := NewProgressService(
		&stubProgressUserDomain{
			getByUserIDFn: func(_ context.Context, userID string) (*domainuser.User, error) {
				switch userID {
				case "800001":
					return boundUser, nil
				case "800002":
					return unboundUser, nil
				case "800003":
					return disabledUser, nil
				default:
					return nil, domainuser.ErrUserNotFound
				}
			},
		},
		domainreading.NewProgressDomainService(store),
		&stubProgressFetcher{
			fetchShelfFn: func(_ context.Context, _ string) (domainreading.RawShelfBooks, error) {
				fetcherCalled = true
				return nil, nil
			},
		},
		ProgressOptions{},
		logger,
	)
	if err != nil {
		t.Fatalf("NewProgressService() error: %v", err)
	}

	// 1. 无会话 -> 401
	if _, err := svc.GetProgressSnapshot(context.Background(), GetProgressRequest{}); !apperr.IsKind(err, apperr.KindAuthUnauthorized) {
		t.Fatalf("missing session err=%v, want KindAuthUnauthorized", err)
	}

	// 2. 账号禁用 -> 401
	ctxDisabled := commonauth.WithSession(context.Background(), commonauth.SessionContext{
		SessionID: "s3", UserID: "800003", Provider: commonauth.ProviderFeishu,
	})
	if _, err := svc.GetProgressSnapshot(ctxDisabled, GetProgressRequest{}); !apperr.IsKind(err, apperr.KindAuthUnauthorized) {
		t.Fatalf("disabled user err=%v, want KindAuthUnauthorized", err)
	}

	// 3. 未绑定微信读书 -> READING_WEREAD_UNBOUND
	ctxUnbound := commonauth.WithSession(context.Background(), commonauth.SessionContext{
		SessionID: "s2", UserID: "800002", Provider: commonauth.ProviderFeishu,
	})
	if _, err := svc.GetProgressSnapshot(ctxUnbound, GetProgressRequest{}); !apperr.IsKind(err, apperr.KindReadingWeReadUnbound) {
		t.Fatalf("unbound user err=%v, want KindReadingWeReadUnbound", err)
	}

	// 4. 已绑定但未同步（冷启动选项 A）-> 503 READING_PROGRESS_UNAVAILABLE 且绝不穿透上游
	ctxBound := commonauth.WithSession(context.Background(), commonauth.SessionContext{
		SessionID: "s1", UserID: "800001", Provider: commonauth.ProviderFeishu,
	})
	if _, err := svc.GetProgressSnapshot(ctxBound, GetProgressRequest{}); !apperr.IsKind(err, apperr.KindReadingProgressUnavailable) {
		t.Fatalf("cold start err=%v, want KindReadingProgressUnavailable", err)
	}
	if fetcherCalled {
		t.Fatal("GetProgressSnapshot must be strictly read-only and never invoke fetcher")
	}

	// 5. 快照为 key_invalid -> 400 READING_WEREAD_KEY_INVALID
	_ = store.Save(context.Background(), domainreading.NewKeyInvalidProgressSnapshot("800001", now), time.Hour)
	if _, err := svc.GetProgressSnapshot(ctxBound, GetProgressRequest{}); !apperr.IsKind(err, apperr.KindReadingWeReadKeyInvalid) {
		t.Fatalf("key_invalid err=%v, want KindReadingWeReadKeyInvalid", err)
	}

	// 6. 正常快照 -> 200 OK
	_ = store.Save(context.Background(), &domainreading.ProgressSnapshot{
		UserID:    "800001",
		Status:    domainreading.ProgressStatusOK,
		UpdatedAt: now,
		Items: []domainreading.ProgressItem{
			{
				BookID:     "b1",
				Title:      "置身事内",
				Author:     "兰小欢",
				Progress:   68,
				LastReadAt: now.Add(-2 * time.Hour),
				URL:        "https://weread.qq.com/web/reader/b1",
			},
		},
	}, time.Hour)
	resp, err := svc.GetProgressSnapshot(ctxBound, GetProgressRequest{})
	if err != nil {
		t.Fatalf("GetProgressSnapshot() unexpected error: %v", err)
	}
	if len(resp.Items) != 1 || resp.Items[0].BookID != "b1" || resp.Items[0].Progress != 68 {
		t.Fatalf("unexpected resp: %+v", resp)
	}
}

func TestProgressService_RefreshAllSingleAndConcurrency(t *testing.T) {
	now := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	store := newMemProgressStore()
	// 为 u_fail 预先存一份旧快照，验证上游失败时旧快照不被覆盖
	oldSnap := &domainreading.ProgressSnapshot{
		UserID:    "u_fail",
		Status:    domainreading.ProgressStatusOK,
		UpdatedAt: now.Add(-12 * time.Hour),
		Items: []domainreading.ProgressItem{
			{BookID: "old_b", Title: "旧书", Author: "作者", Progress: 50, LastReadAt: now.Add(-24 * time.Hour), URL: "https://weread.qq.com/web/reader/old"},
		},
	}
	_ = store.Save(context.Background(), oldSnap, time.Hour)

	uOK, _ := domainuser.NewUser("u_ok", "正常用户", "", "", domainuser.StatusActive, nil, now, now)
	cOK, _ := domainuser.NewCredential("u_ok", domainuser.CredentialProviderWeRead, "enc1", "wrk-••••••••1111", now, now)
	cOK.Secret = "wrk-ok-1111"
	uOK.Credentials = []domainuser.Credential{cOK}

	cInvalid, _ := domainuser.NewCredential("u_invalid", domainuser.CredentialProviderWeRead, "enc2", "wrk-••••••••2222", now, now)
	cInvalid.Secret = "wrk-invalid-2222"

	cFail, _ := domainuser.NewCredential("u_fail", domainuser.CredentialProviderWeRead, "enc3", "wrk-••••••••3333", now, now)
	cFail.Secret = "wrk-fail-3333"

	uUnbound, _ := domainuser.NewUser("u_unbound", "未绑用户", "", "", domainuser.StatusActive, nil, now, now)

	svc, err := NewProgressService(
		&stubProgressUserDomain{
			getByUserIDFn: func(_ context.Context, userID string) (*domainuser.User, error) {
				switch userID {
				case "u_ok":
					return uOK, nil
				case "u_unbound":
					return uUnbound, nil
				default:
					return nil, domainuser.ErrUserNotFound
				}
			},
			listCredsFn: func(_ context.Context, _ domainuser.CredentialProvider) ([]domainuser.Credential, error) {
				return []domainuser.Credential{cOK, cInvalid, cFail}, nil
			},
		},
		domainreading.NewProgressDomainService(store),
		&stubProgressFetcher{
			fetchShelfFn: func(_ context.Context, apiKey string) (domainreading.RawShelfBooks, error) {
				switch apiKey {
				case "wrk-ok-1111":
					return domainreading.RawShelfBooks{
						{BookID: "b1", Title: "书1", Author: "作者1", ReadUpdateTime: now.Add(-time.Hour), URL: "https://weread.qq.com/web/reader/b1"},
						{BookID: "b_secret", Title: "私密", ReadUpdateTime: now.Add(-10 * time.Minute), Secret: true, URL: "https://weread.qq.com/web/reader/bs"},
					}, nil
				case "wrk-invalid-2222":
					return nil, domainreading.ErrProgressWeReadKeyRejected
				default:
					return nil, domainreading.ErrProgressUpstreamUnavailable
				}
			},
			fetchProgressFn: func(_ context.Context, _ string, bookID string) (domainreading.RawBookProgress, error) {
				return domainreading.RawBookProgress{BookID: bookID, Progress: 45, UpdateTime: now.Add(-30 * time.Minute)}, nil
			},
		},
		ProgressOptions{ActiveWindowDays: 30, MaxItems: 5, CandidateLimit: 10, SnapshotTTL: 72 * time.Hour},
		logger,
	)
	if err != nil {
		t.Fatalf("NewProgressService() error: %v", err)
	}
	svc.(*progressService).now = func() time.Time { return now }

	// 1. 全量刷新：3 用户分别成功、密钥失效、上游失败（保留旧快照）
	resp, err := svc.RefreshProgressSnapshots(context.Background(), RefreshProgressRequest{})
	if err != nil {
		t.Fatalf("RefreshProgressSnapshots(all) error: %v", err)
	}
	if resp.TotalUsers != 3 || resp.SucceededUsers != 1 || resp.KeyInvalidUsers != 1 || resp.FailedUsers != 1 {
		t.Fatalf("unexpected all-refresh stats: %+v", resp)
	}

	okSnap, _ := store.GetByUserID(context.Background(), "u_ok")
	if okSnap.Status != domainreading.ProgressStatusOK || len(okSnap.Items) != 1 || okSnap.Items[0].BookID != "b1" {
		t.Fatalf("unexpected u_ok snapshot: %+v", okSnap)
	}
	invSnap, _ := store.GetByUserID(context.Background(), "u_invalid")
	if invSnap.Status != domainreading.ProgressStatusKeyInvalid || len(invSnap.Items) != 0 {
		t.Fatalf("unexpected u_invalid snapshot: %+v", invSnap)
	}
	failSnap, _ := store.GetByUserID(context.Background(), "u_fail")
	if failSnap.UpdatedAt != oldSnap.UpdatedAt || len(failSnap.Items) != 1 || failSnap.Items[0].BookID != "old_b" {
		t.Fatalf("expected u_fail old snapshot preserved, got %+v", failSnap)
	}

	// 2. 定向刷新单个合法用户
	singleResp, err := svc.RefreshProgressSnapshots(context.Background(), RefreshProgressRequest{UserID: "u_ok"})
	if err != nil || singleResp.TotalUsers != 1 || singleResp.SucceededUsers != 1 {
		t.Fatalf("single refresh got (%+v, %v)", singleResp, err)
	}

	// 3. 定向刷新：用户不存在 -> 404，未绑定 -> READING_WEREAD_UNBOUND，非法参数 -> 400
	if _, err := svc.RefreshProgressSnapshots(context.Background(), RefreshProgressRequest{UserID: "u_missing"}); err == nil {
		t.Fatal("expected 404 for missing user")
	} else if appErr, ok := apperr.As(err); !ok || appErr.Code != apperr.CodeUserNotFound {
		t.Fatalf("missing user err=%v, want USER_NOT_FOUND", err)
	}
	if _, err := svc.RefreshProgressSnapshots(context.Background(), RefreshProgressRequest{UserID: "u_unbound"}); !apperr.IsKind(err, apperr.KindReadingWeReadUnbound) {
		t.Fatalf("unbound user err=%v, want KindReadingWeReadUnbound", err)
	}
	if _, err := svc.RefreshProgressSnapshots(context.Background(), RefreshProgressRequest{UserID: "bad user id"}); err == nil {
		t.Fatal("expected error for invalid user_id with whitespace")
	}

	// 4. 并发防重入冲突 -> 409
	started := make(chan struct{})
	release := make(chan struct{})
	svc.(*progressService).fetcher = &stubProgressFetcher{
		fetchShelfFn: func(_ context.Context, _ string) (domainreading.RawShelfBooks, error) {
			close(started)
			<-release
			return nil, errors.New("cancelled")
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
	if _, err := svc.RefreshProgressSnapshots(context.Background(), RefreshProgressRequest{}); !apperr.IsKind(err, apperr.KindReadingProgressRefreshInProgress) {
		t.Fatalf("concurrent full refresh err=%v, want KindReadingProgressRefreshInProgress", err)
	}
	close(release)
	<-done
}

func TestProgressService_ContextCancelPreservesExistingSnapshot(t *testing.T) {
	now := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	store := newMemProgressStore()
	existing := &domainreading.ProgressSnapshot{
		UserID:    "u_cancel",
		Status:    domainreading.ProgressStatusOK,
		UpdatedAt: now.Add(-6 * time.Hour),
		Items: []domainreading.ProgressItem{
			{BookID: "keep_1", Title: "原有在读书", Author: "作者", Progress: 80, LastReadAt: now.Add(-12 * time.Hour), URL: "https://weread.qq.com/web/reader/keep_1"},
		},
	}
	_ = store.Save(context.Background(), existing, time.Hour)

	u, _ := domainuser.NewUser("u_cancel", "取消测试", "", "", domainuser.StatusActive, nil, now, now)
	cred, _ := domainuser.NewCredential("u_cancel", domainuser.CredentialProviderWeRead, "enc", "wrk-••••••••0000", now, now)
	cred.Secret = "wrk-cancel-0000"
	u.Credentials = []domainuser.Credential{cred}

	ctx, cancel := context.WithCancel(context.Background())
	svc, err := NewProgressService(
		&stubProgressUserDomain{
			getByUserIDFn: func(_ context.Context, _ string) (*domainuser.User, error) {
				return u, nil
			},
		},
		domainreading.NewProgressDomainService(store),
		&stubProgressFetcher{
			fetchShelfFn: func(_ context.Context, _ string) (domainreading.RawShelfBooks, error) {
				return domainreading.RawShelfBooks{
					{BookID: "b1", Title: "书1", ReadUpdateTime: now.Add(-time.Hour), URL: "https://weread.qq.com/web/reader/b1"},
					{BookID: "b2", Title: "书2", ReadUpdateTime: now.Add(-2 * time.Hour), URL: "https://weread.qq.com/web/reader/b2"},
				}, nil
			},
			fetchProgressFn: func(_ context.Context, _ string, bookID string) (domainreading.RawBookProgress, error) {
				if bookID == "b1" {
					// 模拟第一本书成功后外部 context 被取消
					cancel()
					return domainreading.RawBookProgress{BookID: "b1", Progress: 30, UpdateTime: now.Add(-30 * time.Minute)}, nil
				}
				return domainreading.RawBookProgress{}, context.Canceled
			},
		},
		ProgressOptions{BookConcurrency: 1},
		logger,
	)
	if err != nil {
		t.Fatalf("NewProgressService() error: %v", err)
	}

	if _, err := svc.RefreshProgressSnapshots(ctx, RefreshProgressRequest{UserID: "u_cancel"}); !apperr.IsKind(err, apperr.KindReadingProgressRefreshFailed) {
		t.Fatalf("RefreshProgressSnapshots(single canceled) err = %v, want KindReadingProgressRefreshFailed", err)
	}
	preserved, _ := store.GetByUserID(context.Background(), "u_cancel")
	if len(preserved.Items) != 1 || preserved.Items[0].BookID != "keep_1" {
		t.Fatalf("expected existing snapshot preserved on cancel, got %+v", preserved)
	}
}

func TestProgressService_RefreshSingleUserUndecryptableAndPerUserTimeout(t *testing.T) {
	now := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	t.Run("bound credential with empty decrypted secret returns refresh failed instead of unbound", func(t *testing.T) {
		u, _ := domainuser.NewUser("u_undec", "无法解密用户", "", "", domainuser.StatusActive, nil, now, now)
		cred, _ := domainuser.NewCredential("u_undec", domainuser.CredentialProviderWeRead, "cipher_unreadable", "wrk-••••••••9999", now, now)
		cred.Secret = "" // 模拟主密钥未配置或轮换后密文无法解密
		u.Credentials = []domainuser.Credential{cred}

		svc, err := NewProgressService(
			&stubProgressUserDomain{
				getByUserIDFn: func(_ context.Context, _ string) (*domainuser.User, error) {
					return u, nil
				},
			},
			domainreading.NewProgressDomainService(newMemProgressStore()),
			&stubProgressFetcher{},
			ProgressOptions{},
			logger,
		)
		if err != nil {
			t.Fatalf("NewProgressService() error: %v", err)
		}

		if _, err := svc.RefreshProgressSnapshots(context.Background(), RefreshProgressRequest{UserID: "u_undec"}); !apperr.IsKind(err, apperr.KindReadingProgressRefreshFailed) {
			t.Fatalf("RefreshProgressSnapshots(undecryptable) err = %v, want KindReadingProgressRefreshFailed", err)
		}
	})

	t.Run("per-user timeout aborts slow user without blocking other users", func(t *testing.T) {
		store := newMemProgressStore()
		credSlow, _ := domainuser.NewCredential("u_slow", domainuser.CredentialProviderWeRead, "enc1", "wrk-••••••••1111", now, now)
		credSlow.Secret = "wrk-slow-1111"
		credFast, _ := domainuser.NewCredential("u_fast", domainuser.CredentialProviderWeRead, "enc2", "wrk-••••••••2222", now, now)
		credFast.Secret = "wrk-fast-2222"

		svc, err := NewProgressService(
			&stubProgressUserDomain{
				listCredsFn: func(_ context.Context, _ domainuser.CredentialProvider) ([]domainuser.Credential, error) {
					return []domainuser.Credential{credSlow, credFast}, nil
				},
			},
			domainreading.NewProgressDomainService(store),
			&stubProgressFetcher{
				fetchShelfFn: func(ctx context.Context, apiKey string) (domainreading.RawShelfBooks, error) {
					if apiKey == "wrk-slow-1111" {
						<-ctx.Done()
						return nil, ctx.Err()
					}
					return domainreading.RawShelfBooks{
						{BookID: "b1", Title: "快书", ReadUpdateTime: now.Add(-time.Hour), URL: "https://weread.qq.com/web/reader/b1"},
					}, nil
				},
				fetchProgressFn: func(_ context.Context, _ string, bookID string) (domainreading.RawBookProgress, error) {
					return domainreading.RawBookProgress{BookID: bookID, Progress: 45, UpdateTime: now.Add(-30 * time.Minute)}, nil
				},
			},
			ProgressOptions{
				UserConcurrency: 2,
				PerUserTimeout:  40 * time.Millisecond,
			},
			logger,
		)
		if err != nil {
			t.Fatalf("NewProgressService() error: %v", err)
		}

		resp, err := svc.RefreshProgressSnapshots(context.Background(), RefreshProgressRequest{})
		if err != nil {
			t.Fatalf("RefreshProgressSnapshots(all) unexpected error: %v", err)
		}
		if resp.TotalUsers != 2 || resp.SucceededUsers != 1 || resp.FailedUsers != 1 {
			t.Fatalf("unexpected refresh summary with per-user timeout: %+v", resp)
		}
		if _, err := store.GetByUserID(context.Background(), "u_fast"); err != nil {
			t.Fatalf("expected fast user snapshot saved, got err=%v", err)
		}
	})
}
