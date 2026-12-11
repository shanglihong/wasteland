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
	getByUserIDFn   func(ctx context.Context, userID string) (*domainuser.User, error)
	getByIdentityFn func(ctx context.Context, provider commonauth.Provider, openID string) (*domainuser.User, error)
	createUserFn    func(ctx context.Context, input domainuser.CreateUserInput, now time.Time) (*domainuser.User, error)
}

func (s *stubUserDomain) GetByUserID(ctx context.Context, userID string) (*domainuser.User, error) {
	if s.getByUserIDFn != nil {
		return s.getByUserIDFn(ctx, userID)
	}
	return nil, domainuser.ErrUserNotFound
}

func (s *stubUserDomain) GetByIdentity(ctx context.Context, provider commonauth.Provider, openID string) (*domainuser.User, error) {
	if s.getByIdentityFn != nil {
		return s.getByIdentityFn(ctx, provider, openID)
	}
	return nil, domainuser.ErrUserNotFound
}

func (s *stubUserDomain) CreateUser(ctx context.Context, input domainuser.CreateUserInput, now time.Time) (*domainuser.User, error) {
	if s.createUserFn != nil {
		return s.createUserFn(ctx, input, now)
	}
	return nil, nil
}

func TestNewServiceValidation(t *testing.T) {
	if _, err := NewService(nil, nil, Options{}); err == nil {
		t.Fatal("expected error when domain service is nil")
	}
}

func TestUserApplicationService(t *testing.T) {
	now := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	sampleUser, err := domainuser.NewUser("800001", "赵六", "https://example.com/a.png", "zhao@example.com", domainuser.StatusActive, nil, now, now)
	if err != nil {
		t.Fatalf("NewUser() error: %v", err)
	}

	t.Run("create delegates to domain service and maps DTO", func(t *testing.T) {
		domainSvc := &stubUserDomain{
			createUserFn: func(_ context.Context, input domainuser.CreateUserInput, ts time.Time) (*domainuser.User, error) {
				if input.DisplayName != "赵六" || input.Identity == nil || input.Identity.OpenID != "ou_800" {
					t.Fatalf("unexpected create input: %+v", input)
				}
				if !ts.Equal(now) {
					t.Fatalf("unexpected timestamp: %v", ts)
				}
				return sampleUser, nil
			},
		}

		svc, err := NewService(domainSvc, logger, Options{Now: func() time.Time { return now }})
		if err != nil {
			t.Fatalf("NewService() error: %v", err)
		}

		resp, err := svc.Create(context.Background(), CreateUserReq{
			DisplayName: "赵六",
			AvatarURL:   "https://example.com/a.png",
			Email:       "zhao@example.com",
			Identity: &CreateIdentityReq{
				Provider: commonauth.ProviderFeishu,
				OpenID:   "ou_800",
			},
		})
		if err != nil {
			t.Fatalf("Create() unexpected error: %v", err)
		}
		if resp.User.UserID != "800001" || resp.User.Status != UserStatusActive || !resp.User.IsActive() {
			t.Fatalf("unexpected Create resp: %+v", resp)
		}
	})

	t.Run("maps domain errors to standard apperr", func(t *testing.T) {
		cases := []struct {
			name       string
			domainErr  error
			wantStatus int
			wantCode   string
		}{
			{"invalid user", domainuser.ErrInvalidUser, http.StatusBadRequest, apperr.CodeUserInvalidParams},
			{"invalid identity", domainuser.ErrInvalidIdentity, http.StatusBadRequest, apperr.CodeUserInvalidParams},
			{"not found", domainuser.ErrUserNotFound, http.StatusNotFound, apperr.CodeUserNotFound},
			{"identity conflict", domainuser.ErrIdentityAlreadyBound, http.StatusConflict, apperr.CodeUserIdentityConflict},
			{"internal", errors.New("db down"), http.StatusInternalServerError, apperr.CodeInternalError},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				svc, _ := NewService(&stubUserDomain{
					getByUserIDFn: func(_ context.Context, _ string) (*domainuser.User, error) {
						return nil, tc.domainErr
					},
				}, logger, Options{})

				_, err := svc.GetByUserID(context.Background(), GetByUserIDReq{UserID: "800001"})
				appErr, ok := apperr.As(err)
				if !ok || appErr.HTTPStatus != tc.wantStatus || appErr.Code != tc.wantCode {
					t.Fatalf("got (%+v, ok=%v), want status=%d code=%s", appErr, ok, tc.wantStatus, tc.wantCode)
				}
			})
		}
	})

	t.Run("query by user_id and identity succeeds", func(t *testing.T) {
		svc, _ := NewService(&stubUserDomain{
			getByUserIDFn: func(_ context.Context, userID string) (*domainuser.User, error) {
				if userID == "800001" {
					return sampleUser, nil
				}
				return nil, domainuser.ErrUserNotFound
			},
			getByIdentityFn: func(_ context.Context, provider commonauth.Provider, openID string) (*domainuser.User, error) {
				if provider == commonauth.ProviderFeishu && openID == "ou_800" {
					return sampleUser, nil
				}
				return nil, domainuser.ErrUserNotFound
			},
		}, logger, Options{})

		byID, err := svc.GetByUserID(context.Background(), GetByUserIDReq{UserID: "800001"})
		if err != nil || byID.User.UserID != "800001" {
			t.Fatalf("GetByUserID() = (%+v, %v)", byID, err)
		}

		byIdentity, err := svc.GetByIdentity(context.Background(), GetByIdentityReq{
			Provider: commonauth.ProviderFeishu,
			OpenID:   "ou_800",
		})
		if err != nil || byIdentity.User.UserID != "800001" {
			t.Fatalf("GetByIdentity() = (%+v, %v)", byIdentity, err)
		}
	})
}
