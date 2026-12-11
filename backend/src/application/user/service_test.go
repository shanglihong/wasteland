package user

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"testing"
	"time"

	"github.com/shanglihong/wasteland/backend/src/common/apperr"
	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
	domainuser "github.com/shanglihong/wasteland/backend/src/domain/user"
)

type stubUserDomain struct {
	getByUserIDFn func(ctx context.Context, userID string) (*domainuser.User, error)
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

func TestNewServiceValidation(t *testing.T) {
	if _, err := NewService(nil, nil); err == nil {
		t.Fatal("expected error when domain service is nil")
	}
}

func TestGetCurrentUser(t *testing.T) {
	now := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	activeUser, err := domainuser.NewUser("800001", "赵六", "https://example.com/a.png", "zhao@example.com", domainuser.StatusActive, nil, now, now)
	if err != nil {
		t.Fatalf("NewUser(active) error: %v", err)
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

	// 正常返回 MySQL 主档资料与当前会话渠道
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
		resp.User.AvatarURL != "https://example.com/a.png" || resp.User.Email != "zhao@example.com" {
		t.Fatalf("unexpected GetCurrentUser resp: %+v", resp)
	}

	// 未登录（无 SessionContext）-> 401
	_, err = svc.GetCurrentUser(context.Background(), CurrentUserReq{})
	if appErr, ok := apperr.As(err); !ok || appErr.HTTPStatus != http.StatusUnauthorized || appErr.Code != apperr.CodeAuthUnauthorized {
		t.Fatalf("missing session got (%+v, ok=%v), want 401 AUTH_UNAUTHORIZED", appErr, ok)
	}

	// 用户主档不存在 -> 401
	ctxMissing := commonauth.WithSession(context.Background(), commonauth.SessionContext{
		SessionID: "sid_2",
		UserID:    "800404",
		Provider:  commonauth.ProviderFeishu,
	})
	_, err = svc.GetCurrentUser(ctxMissing, CurrentUserReq{})
	if appErr, ok := apperr.As(err); !ok || appErr.HTTPStatus != http.StatusUnauthorized || appErr.Code != apperr.CodeAuthUnauthorized {
		t.Fatalf("missing user got (%+v, ok=%v), want 401 AUTH_UNAUTHORIZED", appErr, ok)
	}

	// 账号已禁用 -> 401
	ctxDisabled := commonauth.WithSession(context.Background(), commonauth.SessionContext{
		SessionID: "sid_3",
		UserID:    "800002",
		Provider:  commonauth.ProviderFeishu,
	})
	_, err = svc.GetCurrentUser(ctxDisabled, CurrentUserReq{})
	if appErr, ok := apperr.As(err); !ok || appErr.HTTPStatus != http.StatusUnauthorized || appErr.Code != apperr.CodeAuthUnauthorized {
		t.Fatalf("disabled user got (%+v, ok=%v), want 401 AUTH_UNAUTHORIZED", appErr, ok)
	}

	// 数据库异常 -> 500
	ctxDBErr := commonauth.WithSession(context.Background(), commonauth.SessionContext{
		SessionID: "sid_4",
		UserID:    "800500",
		Provider:  commonauth.ProviderFeishu,
	})
	_, err = svc.GetCurrentUser(ctxDBErr, CurrentUserReq{})
	if appErr, ok := apperr.As(err); !ok || appErr.HTTPStatus != http.StatusInternalServerError || appErr.Code != apperr.CodeInternalError {
		t.Fatalf("db error got (%+v, ok=%v), want 500 INTERNAL_ERROR", appErr, ok)
	}
}
