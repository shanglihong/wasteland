package user

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/shanglihong/wasteland/backend/src/common/apperr"
	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
	domainuser "github.com/shanglihong/wasteland/backend/src/domain/user"
)

type stubUserDomain struct {
	getByUserIDFn      func(ctx context.Context, userID string) (*domainuser.User, error)
	bindCredentialFn   func(ctx context.Context, userID string, provider domainuser.CredentialProvider, rawSecret string, now time.Time) (domainuser.Credential, error)
	unbindCredentialFn func(ctx context.Context, userID string, provider domainuser.CredentialProvider) error
}

func (s *stubUserDomain) GetByUserID(ctx context.Context, userID string) (*domainuser.User, error) {
	if s.getByUserIDFn != nil {
		return s.getByUserIDFn(ctx, userID)
	}
	return nil, domainuser.ErrUserNotFound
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

	t.Run("binds valid key and unbinds idempotently", func(t *testing.T) {
		var unboundUserID string
		var unboundProvider domainuser.CredentialProvider
		svc, err := NewService(&stubUserDomain{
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
		}, logger)
		if err != nil {
			t.Fatalf("NewService() error: %v", err)
		}

		bindResp, err := svc.BindWeReadKey(ctxOK, BindWeReadReq{APIKey: "wrk-valid1234"})
		if err != nil {
			t.Fatalf("BindWeReadKey() error: %v", err)
		}
		if !bindResp.WeRead.Bound || bindResp.WeRead.KeyMask != "wrk-••••••••1234" || bindResp.WeRead.UpdatedAt == "" {
			t.Fatalf("unexpected bindResp: %+v", bindResp)
		}

		unbindResp, err := svc.UnbindWeReadKey(ctxOK, UnbindWeReadReq{})
		if err != nil {
			t.Fatalf("UnbindWeReadKey() error: %v", err)
		}
		if unboundUserID != "800001" || unboundProvider != domainuser.CredentialProviderWeRead || unbindResp.WeRead.Bound || unbindResp.WeRead.KeyMask != "" {
			t.Fatalf("unexpected unbindResp=%+v unboundUserID=%q provider=%q", unbindResp, unboundUserID, unboundProvider)
		}
	})

	t.Run("maps invalid secret and unconfigured cipher errors", func(t *testing.T) {
		svc, _ := NewService(&stubUserDomain{
			getByUserIDFn: func(_ context.Context, _ string) (*domainuser.User, error) {
				return activeUser, nil
			},
			bindCredentialFn: func(_ context.Context, _ string, _ domainuser.CredentialProvider, rawSecret string, _ time.Time) (domainuser.Credential, error) {
				if rawSecret == "unconfigured" {
					return domainuser.Credential{}, domainuser.ErrCredentialCipherUnconfigured
				}
				return domainuser.Credential{}, domainuser.ErrInvalidCredentialSecret
			},
		}, logger)

		_, err := svc.BindWeReadKey(ctxOK, BindWeReadReq{APIKey: "bad"})
		if !apperr.IsKind(err, apperr.KindUserInvalidWeReadKey) {
			t.Fatalf("invalid key got err=%v, want KindUserInvalidWeReadKey", err)
		}

		_, err = svc.BindWeReadKey(ctxOK, BindWeReadReq{APIKey: "unconfigured"})
		if !apperr.IsKind(err, apperr.KindUserCredentialUnconfigured) {
			t.Fatalf("unconfigured cipher got err=%v, want KindUserCredentialUnconfigured", err)
		}
	})
}
