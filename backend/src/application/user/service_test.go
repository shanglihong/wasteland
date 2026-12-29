package user

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/shanglihong/wasteland/backend/src/common/apperr"
	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
	commonevent "github.com/shanglihong/wasteland/backend/src/common/event"
	domainuser "github.com/shanglihong/wasteland/backend/src/domain/user"
)

type stubUserDomain struct {
	getByUserIDFn        func(ctx context.Context, userID string) (*domainuser.User, error)
	cipherUnconfigured   bool
	bindCredentialFn     func(ctx context.Context, userID string, provider domainuser.CredentialProvider, rawSecret string, now time.Time) (domainuser.Credential, error)
	unbindCredentialFn   func(ctx context.Context, userID string, provider domainuser.CredentialProvider) error
	saveQuickLinksFn     func(ctx context.Context, userID string, items []domainuser.QuickLink, now time.Time) ([]domainuser.QuickLink, error)
	resetQuickLinksFn    func(ctx context.Context, userID string, now time.Time) error
	saveSearchEnginesFn  func(ctx context.Context, userID string, items []domainuser.SearchEngine, now time.Time) ([]domainuser.SearchEngine, error)
	resetSearchEnginesFn func(ctx context.Context, userID string, now time.Time) error
}

func (s *stubUserDomain) IsCredentialCipherConfigured() bool {
	return !s.cipherUnconfigured
}

func (s *stubUserDomain) GetByUserID(ctx context.Context, userID string) (*domainuser.User, error) {
	if s.getByUserIDFn != nil {
		return s.getByUserIDFn(ctx, userID)
	}
	return nil, domainuser.ErrUserNotFound
}

func (s *stubUserDomain) GetActiveByUserID(ctx context.Context, userID string) (*domainuser.User, error) {
	u, err := s.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !u.IsActive() {
		return nil, domainuser.ErrUserDisabled
	}
	return u, nil
}

func (s *stubUserDomain) GetByIdentity(_ context.Context, _ commonauth.Provider, _ string) (*domainuser.User, error) {
	return nil, domainuser.ErrUserNotFound
}

func (s *stubUserDomain) CreateUser(_ context.Context, _ domainuser.CreateUserInput, _ time.Time) (*domainuser.User, error) {
	return nil, nil
}

func (s *stubUserDomain) BindCredential(ctx context.Context, userID string, provider domainuser.CredentialProvider, rawSecret string, now time.Time) (domainuser.Credential, error) {
	if s.bindCredentialFn != nil {
		return s.bindCredentialFn(ctx, userID, provider, rawSecret, now)
	}
	return domainuser.Credential{}, nil
}

func (s *stubUserDomain) UnbindCredential(ctx context.Context, userID string, provider domainuser.CredentialProvider) error {
	if s.unbindCredentialFn != nil {
		return s.unbindCredentialFn(ctx, userID, provider)
	}
	return nil
}

func (s *stubUserDomain) ListActiveCredentialsByProvider(_ context.Context, _ domainuser.CredentialProvider) ([]domainuser.Credential, error) {
	return nil, nil
}

func (s *stubUserDomain) SaveQuickLinks(ctx context.Context, userID string, items []domainuser.QuickLink, now time.Time) ([]domainuser.QuickLink, error) {
	if s.saveQuickLinksFn != nil {
		return s.saveQuickLinksFn(ctx, userID, items, now)
	}
	return domainuser.NormalizeQuickLinks(items)
}

func (s *stubUserDomain) ResetQuickLinks(ctx context.Context, userID string, now time.Time) error {
	if s.resetQuickLinksFn != nil {
		return s.resetQuickLinksFn(ctx, userID, now)
	}
	return nil
}

func (s *stubUserDomain) SaveSearchEngines(ctx context.Context, userID string, items []domainuser.SearchEngine, now time.Time) ([]domainuser.SearchEngine, error) {
	if s.saveSearchEnginesFn != nil {
		return s.saveSearchEnginesFn(ctx, userID, items, now)
	}
	return domainuser.NormalizeSearchEngines(items)
}

func (s *stubUserDomain) ResetSearchEngines(ctx context.Context, userID string, now time.Time) error {
	if s.resetSearchEnginesFn != nil {
		return s.resetSearchEnginesFn(ctx, userID, now)
	}
	return nil
}

func (s *stubUserDomain) GetUserConfig(_ context.Context, _ string, _ string) (*domainuser.Config, error) {
	return nil, nil
}

func (s *stubUserDomain) SaveUserConfig(_ context.Context, _ string, _ string, _ bool, _ json.RawMessage, _ time.Time) (*domainuser.Config, error) {
	return &domainuser.Config{}, nil
}

func (s *stubUserDomain) ListActiveUserIDsByEnabledConfig(_ context.Context, _ string) ([]string, error) {
	return nil, nil
}

type stubCredentialVerifier struct {
	provider domainuser.CredentialProvider
	verifyFn func(ctx context.Context, secret string) error
	calls    int
	lastKey  string
}

func (s *stubCredentialVerifier) Provider() domainuser.CredentialProvider {
	if s.provider == "" {
		return domainuser.CredentialProviderWeRead
	}
	return s.provider
}

func (s *stubCredentialVerifier) Verify(ctx context.Context, secret string) error {
	s.calls++
	s.lastKey = secret
	if s.verifyFn != nil {
		return s.verifyFn(ctx, secret)
	}
	return nil
}

type stubEventPublisher struct {
	events []commonevent.Event
	err    error
}

func (s *stubEventPublisher) Publish(_ context.Context, events ...commonevent.Event) error {
	s.events = append(s.events, events...)
	return s.err
}

func TestNewServiceValidation(t *testing.T) {
	if _, err := NewService(nil, nil); err == nil {
		t.Fatal("expected error when user domain service is nil")
	}
}

func TestGetCurrentUser(t *testing.T) {
	now := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	activeUser, err := domainuser.NewUser("800001", "赵六", "https://example.com/a.png", "zhao@example.com", domainuser.StatusActive, nil, now, now)
	if err != nil {
		t.Fatalf("NewUser(active) error: %v", err)
	}
	wereadCred, err := domainuser.NewCredential("800001", domainuser.CredentialProviderWeRead, "cipher_abc", "wrk-••••••••9876", now, now)
	if err != nil {
		t.Fatalf("NewCredential() error: %v", err)
	}
	activeUser.Credentials = []domainuser.Credential{wereadCred}

	unboundUser, err := domainuser.NewUser("800003", "未绑用户", "", "", domainuser.StatusActive, nil, now, now)
	if err != nil {
		t.Fatalf("NewUser(unbound) error: %v", err)
	}
	disabledUser, err := domainuser.NewUser("800002", "禁用用户", "", "", domainuser.StatusDisabled, nil, now, now)
	if err != nil {
		t.Fatalf("NewUser(disabled) error: %v", err)
	}

	svc, err := NewService(&stubUserDomain{
		getByUserIDFn: func(_ context.Context, userID string) (*domainuser.User, error) {
			switch userID {
			case "800001":
				return activeUser, nil
			case "800002":
				return disabledUser, nil
			case "800003":
				return unboundUser, nil
			case "800500":
				return nil, errors.New("mysql connection lost")
			default:
				return nil, domainuser.ErrUserNotFound
			}
		},
	}, logger)
	if err != nil {
		t.Fatalf("NewService() unexpected error: %v", err)
	}

	// 已绑定微信读书用户：从聚合根提取主档资料与脱敏绑定摘要
	ctxOK := commonauth.WithSession(context.Background(), commonauth.SessionContext{
		SessionID:   "sid_1",
		UserID:      "800001",
		Provider:    commonauth.ProviderFeishu,
		DisplayName: "旧缓存昵称",
	})
	resp, err := svc.GetCurrentUser(ctxOK, CurrentUserReq{})
	if err != nil {
		t.Fatalf("GetCurrentUser() unexpected error: %v", err)
	}
	if resp.User.ID != "800001" || resp.User.Name != "赵六" || resp.User.Provider != commonauth.ProviderFeishu ||
		resp.User.AvatarURL != "https://example.com/a.png" || resp.User.Email != "zhao@example.com" ||
		!resp.User.WeRead.Bound || resp.User.WeRead.KeyMask != "wrk-••••••••9876" || resp.User.WeRead.UpdatedAt != "2026-12-11T10:00:00Z" {
		t.Fatalf("unexpected GetCurrentUser resp: %+v", resp)
	}

	// 未绑定微信读书用户：weread.bound 为 false 且省略摘要与时间
	ctxUnbound := commonauth.WithSession(context.Background(), commonauth.SessionContext{
		SessionID: "sid_unbound",
		UserID:    "800003",
		Provider:  commonauth.ProviderFeishu,
	})
	respUnbound, err := svc.GetCurrentUser(ctxUnbound, CurrentUserReq{})
	if err != nil {
		t.Fatalf("GetCurrentUser(unbound) unexpected error: %v", err)
	}
	if respUnbound.User.WeRead.Bound || respUnbound.User.WeRead.KeyMask != "" || respUnbound.User.WeRead.UpdatedAt != "" {
		t.Fatalf("unexpected unbound weread view: %+v", respUnbound.User.WeRead)
	}

	// 未登录（无 SessionContext）-> KindAuthUnauthorized
	_, err = svc.GetCurrentUser(context.Background(), CurrentUserReq{})
	if !apperr.IsKind(err, apperr.KindAuthUnauthorized) {
		t.Fatalf("missing session got err=%v, want KindAuthUnauthorized", err)
	}

	// 用户主档不存在 -> KindAuthUnauthorized
	ctxMissing := commonauth.WithSession(context.Background(), commonauth.SessionContext{
		SessionID: "sid_2",
		UserID:    "800404",
		Provider:  commonauth.ProviderFeishu,
	})
	_, err = svc.GetCurrentUser(ctxMissing, CurrentUserReq{})
	if !apperr.IsKind(err, apperr.KindAuthUnauthorized) {
		t.Fatalf("missing user got err=%v, want KindAuthUnauthorized", err)
	}

	// 账号已禁用 -> KindAuthUnauthorized
	ctxDisabled := commonauth.WithSession(context.Background(), commonauth.SessionContext{
		SessionID: "sid_3",
		UserID:    "800002",
		Provider:  commonauth.ProviderFeishu,
	})
	_, err = svc.GetCurrentUser(ctxDisabled, CurrentUserReq{})
	if !apperr.IsKind(err, apperr.KindAuthUnauthorized) {
		t.Fatalf("disabled user got err=%v, want KindAuthUnauthorized", err)
	}

	// 数据库异常 -> KindUserServiceFailed
	ctxDBErr := commonauth.WithSession(context.Background(), commonauth.SessionContext{
		SessionID: "sid_4",
		UserID:    "800500",
		Provider:  commonauth.ProviderFeishu,
	})
	_, err = svc.GetCurrentUser(ctxDBErr, CurrentUserReq{})
	if !apperr.IsKind(err, apperr.KindUserServiceFailed) {
		t.Fatalf("db error got err=%v, want KindUserServiceFailed", err)
	}
}

func TestBindAndUnbindWeReadKey(t *testing.T) {
	now := time.Date(2026, 12, 15, 6, 30, 0, 0, time.UTC)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	activeUser, _ := domainuser.NewUser("800001", "赵六", "", "", domainuser.StatusActive, nil, now, now)
	ctxOK := commonauth.WithSession(context.Background(), commonauth.SessionContext{
		SessionID: "sid_1",
		UserID:    "800001",
		Provider:  commonauth.ProviderFeishu,
	})

	t.Run("binds valid key after verification and unbinds idempotently", func(t *testing.T) {
		var unboundUserID string
		var unboundProvider domainuser.CredentialProvider
		verifier := &stubCredentialVerifier{}
		pub := &stubEventPublisher{}
		svc, err := NewServiceWithPublisher(&stubUserDomain{
			getByUserIDFn: func(_ context.Context, _ string) (*domainuser.User, error) {
				return activeUser, nil
			},
			bindCredentialFn: func(_ context.Context, userID string, provider domainuser.CredentialProvider, rawSecret string, ts time.Time) (domainuser.Credential, error) {
				if userID != "800001" || provider != domainuser.CredentialProviderWeRead || rawSecret != "wrk-valid1234" {
					t.Fatalf("unexpected BindCredential args: userID=%q provider=%q rawSecret=%q", userID, provider, rawSecret)
				}
				return domainuser.NewCredential(userID, provider, "enc_val", "wrk-••••••••1234", ts, ts)
			},
			unbindCredentialFn: func(_ context.Context, userID string, provider domainuser.CredentialProvider) error {
				unboundUserID = userID
				unboundProvider = provider
				return nil
			},
		}, pub, logger, verifier)
		if err != nil {
			t.Fatalf("NewServiceWithPublisher() error: %v", err)
		}

		bindResp, err := svc.BindWeReadKey(ctxOK, BindWeReadReq{APIKey: "  wrk-valid1234  "})
		if err != nil {
			t.Fatalf("BindWeReadKey() error: %v", err)
		}
		if verifier.calls != 1 || verifier.lastKey != "wrk-valid1234" {
			t.Fatalf("expected verifier called once with normalized key, got calls=%d key=%q", verifier.calls, verifier.lastKey)
		}
		if !bindResp.WeRead.Bound || bindResp.WeRead.KeyMask != "wrk-••••••••1234" || bindResp.WeRead.UpdatedAt == "" {
			t.Fatalf("unexpected bindResp: %+v", bindResp)
		}
		if len(pub.events) != 1 {
			t.Fatalf("expected 1 event published after bind, got %d", len(pub.events))
		}
		boundEvt, ok := pub.events[0].(commonevent.UserWeReadCredentialChanged)
		if !ok || boundEvt.UserID != "800001" || boundEvt.Action != commonevent.WeReadCredentialActionBound {
			t.Fatalf("unexpected bound event: %+v", pub.events[0])
		}

		// 即使事件发布返回错误，解绑主流程仍应成功
		pub.err = errors.New("subscriber failed")
		unbindResp, err := svc.UnbindWeReadKey(ctxOK, UnbindWeReadReq{})
		if err != nil {
			t.Fatalf("UnbindWeReadKey() error: %v", err)
		}
		if unboundUserID != "800001" || unboundProvider != domainuser.CredentialProviderWeRead || unbindResp.WeRead.Bound || unbindResp.WeRead.KeyMask != "" {
			t.Fatalf("unexpected unbindResp=%+v unboundUserID=%q provider=%q", unbindResp, unboundUserID, unboundProvider)
		}
		if len(pub.events) != 2 {
			t.Fatalf("expected 2 events published after unbind, got %d", len(pub.events))
		}
		unboundEvt, ok := pub.events[1].(commonevent.UserWeReadCredentialChanged)
		if !ok || unboundEvt.UserID != "800001" || unboundEvt.Action != commonevent.WeReadCredentialActionUnbound {
			t.Fatalf("unexpected unbound event: %+v", pub.events[1])
		}
	})

	t.Run("rejects malformed key locally without invoking verifier or domain", func(t *testing.T) {
		verifier := &stubCredentialVerifier{}
		bindCalled := false
		svc, _ := NewService(&stubUserDomain{
			getByUserIDFn: func(_ context.Context, _ string) (*domainuser.User, error) {
				return activeUser, nil
			},
			bindCredentialFn: func(_ context.Context, _ string, _ domainuser.CredentialProvider, _ string, _ time.Time) (domainuser.Credential, error) {
				bindCalled = true
				return domainuser.Credential{}, nil
			},
		}, logger, verifier)

		_, err := svc.BindWeReadKey(ctxOK, BindWeReadReq{APIKey: "bad"})
		if !apperr.IsKind(err, apperr.KindUserInvalidWeReadKey) {
			t.Fatalf("invalid key got err=%v, want KindUserInvalidWeReadKey", err)
		}
		if verifier.calls != 0 || bindCalled {
			t.Fatalf("malformed key must fail fast: verifierCalls=%d bindCalled=%v", verifier.calls, bindCalled)
		}
	})

	t.Run("maps verifier rejected, unavailable, missing verifier and unconfigured cipher errors", func(t *testing.T) {
		bindCalled := false
		domainStub := &stubUserDomain{
			getByUserIDFn: func(_ context.Context, _ string) (*domainuser.User, error) {
				return activeUser, nil
			},
			bindCredentialFn: func(_ context.Context, _ string, _ domainuser.CredentialProvider, _ string, _ time.Time) (domainuser.Credential, error) {
				bindCalled = true
				return domainuser.Credential{}, domainuser.ErrCredentialCipherUnconfigured
			},
		}

		// 上游拒绝密钥 -> KindUserWeReadKeyRejected 且不写库
		svcRejected, _ := NewService(domainStub, logger, &stubCredentialVerifier{
			verifyFn: func(_ context.Context, _ string) error {
				return domainuser.ErrCredentialVerifyRejected
			},
		})
		_, err := svcRejected.BindWeReadKey(ctxOK, BindWeReadReq{APIKey: "wrk-rejected-1234"})
		if !apperr.IsKind(err, apperr.KindUserWeReadKeyRejected) {
			t.Fatalf("rejected key got err=%v, want KindUserWeReadKeyRejected", err)
		}
		if bindCalled {
			t.Fatal("BindCredential must not be called when verifier rejects key")
		}

		// 上游不可用 -> KindUserWeReadUnavailable 且不写库
		svcUnavailable, _ := NewService(domainStub, logger, &stubCredentialVerifier{
			verifyFn: func(_ context.Context, _ string) error {
				return domainuser.ErrCredentialVerifyUnavailable
			},
		})
		_, err = svcUnavailable.BindWeReadKey(ctxOK, BindWeReadReq{APIKey: "wrk-timeout-1234"})
		if !apperr.IsKind(err, apperr.KindUserWeReadUnavailable) {
			t.Fatalf("unavailable upstream got err=%v, want KindUserWeReadUnavailable", err)
		}
		if bindCalled {
			t.Fatal("BindCredential must not be called when upstream is unavailable")
		}

		// 未注册校验器 -> 安全失败返回 KindUserWeReadUnavailable 且不写库
		svcNoVerifier, _ := NewService(domainStub, logger)
		_, err = svcNoVerifier.BindWeReadKey(ctxOK, BindWeReadReq{APIKey: "wrk-noverifier-1234"})
		if !apperr.IsKind(err, apperr.KindUserWeReadUnavailable) {
			t.Fatalf("missing verifier got err=%v, want KindUserWeReadUnavailable", err)
		}
		if bindCalled {
			t.Fatal("BindCredential must not be called when verifier is missing")
		}

		// 服务端未配置加密主密钥 -> 前置快速失败返回 KindUserCredentialUnconfigured，且不发起外部探测
		unconfiguredVerifier := &stubCredentialVerifier{}
		unconfiguredDomain := &stubUserDomain{
			cipherUnconfigured: true,
			getByUserIDFn: func(_ context.Context, _ string) (*domainuser.User, error) {
				return activeUser, nil
			},
		}
		svcPrecheckUnconfigured, _ := NewService(unconfiguredDomain, logger, unconfiguredVerifier)
		_, err = svcPrecheckUnconfigured.BindWeReadKey(ctxOK, BindWeReadReq{APIKey: "wrk-unconfigured-1234"})
		if !apperr.IsKind(err, apperr.KindUserCredentialUnconfigured) {
			t.Fatalf("precheck unconfigured cipher got err=%v, want KindUserCredentialUnconfigured", err)
		}
		if unconfiguredVerifier.calls != 0 {
			t.Fatalf("verifier must not be called when cipher is unconfigured, got calls=%d", unconfiguredVerifier.calls)
		}

		// 兜底：即使前置检查放行，BindCredential 返回 ErrCredentialCipherUnconfigured 仍映射为 KindUserCredentialUnconfigured
		svcUnconfigured, _ := NewService(domainStub, logger, &stubCredentialVerifier{})
		_, err = svcUnconfigured.BindWeReadKey(ctxOK, BindWeReadReq{APIKey: "wrk-unconfigured-1234"})
		if !apperr.IsKind(err, apperr.KindUserCredentialUnconfigured) {
			t.Fatalf("unconfigured cipher got err=%v, want KindUserCredentialUnconfigured", err)
		}
		if !bindCalled {
			t.Fatal("expected BindCredential to be invoked after verifier passes")
		}
	})
}

func TestUserPreferencesApplicationService(t *testing.T) {
	now := time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	activeUser, _ := domainuser.NewUser("800001", "赵六", "", "", domainuser.StatusActive, nil, now, now)
	emptyLinks := []domainuser.QuickLink{}
	customEngines := []domainuser.SearchEngine{
		{ID: "google", Name: "Google", SearchURLTemplate: "https://www.google.com/search?q={query}", Placeholder: "在 Google 上搜索..."},
	}
	activeUser.Preferences = domainuser.Preferences{
		QuickLinks:    &emptyLinks,
		SearchEngines: &customEngines,
	}

	ctxOK := commonauth.WithSession(context.Background(), commonauth.SessionContext{
		SessionID: "sid_pref",
		UserID:    "800001",
		Provider:  commonauth.ProviderFeishu,
	})

	t.Run("GetCurrentUser returns custom preferences including empty quickLinks", func(t *testing.T) {
		svc, _ := NewService(&stubUserDomain{
			getByUserIDFn: func(_ context.Context, _ string) (*domainuser.User, error) {
				return activeUser, nil
			},
		}, logger)

		resp, err := svc.GetCurrentUser(ctxOK, CurrentUserReq{})
		if err != nil {
			t.Fatalf("GetCurrentUser() error: %v", err)
		}
		if resp.User.Preferences == nil ||
			resp.User.Preferences.QuickLinks == nil || len(*resp.User.Preferences.QuickLinks) != 0 ||
			resp.User.Preferences.SearchEngines == nil || len(*resp.User.Preferences.SearchEngines) != 1 ||
			(*resp.User.Preferences.SearchEngines)[0].ID != "google" {
			t.Fatalf("unexpected preferences view: %+v", resp.User.Preferences)
		}
	})

	t.Run("Update and Reset QuickLinks and SearchEngines", func(t *testing.T) {
		var resetLinksCalled, resetEnginesCalled bool
		svc, _ := NewService(&stubUserDomain{
			getByUserIDFn: func(_ context.Context, _ string) (*domainuser.User, error) {
				return activeUser, nil
			},
			resetQuickLinksFn: func(_ context.Context, userID string, _ time.Time) error {
				if userID != "800001" {
					t.Fatalf("unexpected userID=%q", userID)
				}
				resetLinksCalled = true
				return nil
			},
			resetSearchEnginesFn: func(_ context.Context, userID string, _ time.Time) error {
				if userID != "800001" {
					t.Fatalf("unexpected userID=%q", userID)
				}
				resetEnginesCalled = true
				return nil
			},
		}, logger)

		qlResp, err := svc.UpdateQuickLinks(ctxOK, UpdateQuickLinksReq{
			Items: []QuickLinkView{{ID: "github", Name: "GitHub", URL: "https://github.com"}},
		})
		if err != nil || qlResp.QuickLinks == nil || len(*qlResp.QuickLinks) != 1 || (*qlResp.QuickLinks)[0].ID != "github" {
			t.Fatalf("UpdateQuickLinks() = (%+v, %v)", qlResp, err)
		}

		qlResetResp, err := svc.ResetQuickLinks(ctxOK, ResetQuickLinksReq{})
		if err != nil || qlResetResp.QuickLinks != nil || !resetLinksCalled {
			t.Fatalf("ResetQuickLinks() = (%+v, %v, called=%v)", qlResetResp, err, resetLinksCalled)
		}

		seResp, err := svc.UpdateSearchEngines(ctxOK, UpdateSearchEnginesReq{
			Items: []SearchEngineView{{ID: "mdn", Name: "MDN", SearchURLTemplate: "https://developer.mozilla.org/zh-CN/search?q={query}"}},
		})
		if err != nil || seResp.SearchEngines == nil || len(*seResp.SearchEngines) != 1 || (*seResp.SearchEngines)[0].ID != "mdn" {
			t.Fatalf("UpdateSearchEngines() = (%+v, %v)", seResp, err)
		}

		seResetResp, err := svc.ResetSearchEngines(ctxOK, ResetSearchEnginesReq{})
		if err != nil || seResetResp.SearchEngines != nil || !resetEnginesCalled {
			t.Fatalf("ResetSearchEngines() = (%+v, %v, called=%v)", seResetResp, err, resetEnginesCalled)
		}
	})

	t.Run("maps invalid params and storage errors to apperr kinds", func(t *testing.T) {
		svc, _ := NewService(&stubUserDomain{
			getByUserIDFn: func(_ context.Context, _ string) (*domainuser.User, error) {
				return activeUser, nil
			},
			resetQuickLinksFn: func(_ context.Context, _ string, _ time.Time) error {
				return errors.New("mysql down")
			},
		}, logger)

		if _, err := svc.UpdateQuickLinks(ctxOK, UpdateQuickLinksReq{Items: nil}); !apperr.IsKind(err, apperr.KindUserInvalidQuickLinks) {
			t.Fatalf("UpdateQuickLinks(nil) err = %v, want KindUserInvalidQuickLinks", err)
		}
		if _, err := svc.UpdateSearchEngines(ctxOK, UpdateSearchEnginesReq{Items: []SearchEngineView{}}); !apperr.IsKind(err, apperr.KindUserInvalidSearchEngines) {
			t.Fatalf("UpdateSearchEngines(empty) err = %v, want KindUserInvalidSearchEngines", err)
		}
		if _, err := svc.ResetQuickLinks(ctxOK, ResetQuickLinksReq{}); !apperr.IsKind(err, apperr.KindUserPreferencesResetFailed) {
			t.Fatalf("ResetQuickLinks(db err) err = %v, want KindUserPreferencesResetFailed", err)
		}
	})
}

func TestEnsureWeReadBound(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	boundUser, _ := domainuser.NewUser("800001", "已绑用户", "", "", domainuser.StatusActive, nil, now, now)
	cred, _ := domainuser.NewCredential("800001", domainuser.CredentialProviderWeRead, "enc", "wrk-••••••••1234", now, now)
	boundUser.Credentials = []domainuser.Credential{cred}

	unboundUser, _ := domainuser.NewUser("800002", "未绑用户", "", "", domainuser.StatusActive, nil, now, now)
	disabledUser, _ := domainuser.NewUser("800003", "禁用用户", "", "", domainuser.StatusDisabled, nil, now, now)

	svc, err := NewService(&stubUserDomain{
		getByUserIDFn: func(_ context.Context, userID string) (*domainuser.User, error) {
			switch userID {
			case "800001":
				return boundUser, nil
			case "800002":
				return unboundUser, nil
			case "800003":
				return disabledUser, nil
			case "800004":
				return nil, errors.New("mysql down")
			default:
				return nil, domainuser.ErrUserNotFound
			}
		},
	}, logger)
	if err != nil {
		t.Fatalf("NewService() error: %v", err)
	}

	ctxWith := func(userID string) context.Context {
		return commonauth.WithSession(context.Background(), commonauth.SessionContext{
			SessionID: "sid", UserID: userID, Provider: commonauth.ProviderFeishu,
		})
	}

	if err := svc.EnsureWeReadBound(ctxWith("800001")); err != nil {
		t.Fatalf("EnsureWeReadBound(bound) unexpected error: %v", err)
	}
	if err := svc.EnsureWeReadBound(ctxWith("800002")); !apperr.IsKind(err, apperr.KindReadingWeReadUnbound) {
		t.Fatalf("EnsureWeReadBound(unbound) err = %v, want KindReadingWeReadUnbound", err)
	}
	if err := svc.EnsureWeReadBound(context.Background()); !apperr.IsKind(err, apperr.KindAuthUnauthorized) {
		t.Fatalf("EnsureWeReadBound(no session) err = %v, want KindAuthUnauthorized", err)
	}
	if err := svc.EnsureWeReadBound(ctxWith("800003")); !apperr.IsKind(err, apperr.KindAuthUnauthorized) {
		t.Fatalf("EnsureWeReadBound(disabled) err = %v, want KindAuthUnauthorized", err)
	}
	if err := svc.EnsureWeReadBound(ctxWith("800004")); !apperr.IsKind(err, apperr.KindUserServiceFailed) {
		t.Fatalf("EnsureWeReadBound(db error) err = %v, want KindUserServiceFailed", err)
	}
}
