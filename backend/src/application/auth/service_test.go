package auth

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/shanglihong/wasteland/backend/src/common/apperr"
	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
	domainauth "github.com/shanglihong/wasteland/backend/src/domain/auth"
)

type stubAuthDomainService struct {
	issuedSession *domainauth.Session
	issueErr      error
	issueCalls    int
	issuedUserID  string
	issuedTTL     time.Duration
	issuedNow     time.Time

	verifiedSession *domainauth.Session
	verifyErr       error
	verifyCalls     int
	verifiedID      string

	revokeErr   error
	revokeCalls int
	revokedID   string
}

func (s *stubAuthDomainService) IssueSession(
	_ context.Context,
	userID string,
	provider commonauth.Provider,
	ttl time.Duration,
	now time.Time,
) (*domainauth.Session, error) {
	s.issueCalls++
	s.issuedUserID = userID
	s.issuedTTL = ttl
	s.issuedNow = now
	if s.issueErr != nil {
		return nil, s.issueErr
	}
	if s.issuedSession != nil {
		return s.issuedSession, nil
	}
	return domainauth.NewSession("sid_issued_123", userID, provider, now)
}

func (s *stubAuthDomainService) VerifySession(_ context.Context, sessionID string) (*domainauth.Session, error) {
	s.verifyCalls++
	s.verifiedID = sessionID
	return s.verifiedSession, s.verifyErr
}

func (s *stubAuthDomainService) RevokeSession(_ context.Context, sessionID string) error {
	s.revokeCalls++
	s.revokedID = sessionID
	return s.revokeErr
}

type stubOAuthProvider struct {
	provider       commonauth.Provider
	identity       domainauth.OAuthIdentity
	err            error
	calls          int
	gotCode        string
	gotRedirectURI string
}

func (s *stubOAuthProvider) Provider() commonauth.Provider {
	return s.provider
}

func (s *stubOAuthProvider) ExchangeCode(_ context.Context, code, redirectURI string) (domainauth.OAuthIdentity, error) {
	s.calls++
	s.gotCode = code
	s.gotRedirectURI = redirectURI
	return s.identity, s.err
}

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func assertAppError(t *testing.T, err error, wantStatus int, wantCode string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error (%d %s), got nil", wantStatus, wantCode)
	}
	appErr, ok := apperr.As(err)
	if !ok {
		t.Fatalf("expected *apperr.Error, got %T (%v)", err, err)
	}
	if appErr.HTTPStatus != wantStatus || appErr.Code != wantCode {
		t.Fatalf("got error (%d %s), want (%d %s)", appErr.HTTPStatus, appErr.Code, wantStatus, wantCode)
	}
}

func TestNewServiceValidation(t *testing.T) {
	domainSvc := &stubAuthDomainService{}
	validOpts := Options{SessionTTL: 24 * time.Hour}

	if _, err := NewService(nil, discardLogger(), validOpts); err == nil {
		t.Fatal("expected error for nil authDomain")
	}
	if _, err := NewService(domainSvc, discardLogger(), Options{SessionTTL: 0}); err == nil {
		t.Fatal("expected error for zero SessionTTL")
	}
	if _, err := NewService(domainSvc, discardLogger(), validOpts, &stubOAuthProvider{provider: "invalid"}); err == nil {
		t.Fatal("expected error for invalid oauth provider")
	}
	if _, err := NewService(
		domainSvc,
		discardLogger(),
		validOpts,
		&stubOAuthProvider{provider: commonauth.ProviderFeishu},
		&stubOAuthProvider{provider: commonauth.ProviderFeishu},
	); err == nil {
		t.Fatal("expected error for duplicate oauth provider")
	}
}

func TestExchangeFeishuCode(t *testing.T) {
	baseOpts := Options{
		SessionTTL:                24 * time.Hour,
		FeishuAllowedRedirectURIs: []string{"http://localhost:5173/auth/lark/callback"},
	}

	t.Run("exchanges code and returns normalized OAuthIdentity", func(t *testing.T) {
		feishuProvider := &stubOAuthProvider{
			provider: commonauth.ProviderFeishu,
			identity: domainauth.OAuthIdentity{
				Provider:    commonauth.ProviderFeishu,
				OpenID:      "ou_123",
				UnionID:     "on_456",
				TenantKey:   "tk_789",
				DisplayName: "张三",
				AvatarURL:   "https://example.com/a.png",
				Email:       "zhangsan@example.com",
			},
		}
		svc, err := NewService(&stubAuthDomainService{}, discardLogger(), baseOpts, feishuProvider)
		if err != nil {
			t.Fatalf("NewService() unexpected error: %v", err)
		}

		identity, err := svc.ExchangeFeishuCode(context.Background(), FeishuCallbackInput{
			Code:        "code_abc",
			State:       "state_xyz",
			RedirectURI: "http://localhost:5173/auth/lark/callback",
		})
		if err != nil {
			t.Fatalf("ExchangeFeishuCode() unexpected error: %v", err)
		}
		if feishuProvider.calls != 1 || feishuProvider.gotCode != "code_abc" || feishuProvider.gotRedirectURI != "http://localhost:5173/auth/lark/callback" {
			t.Fatalf("unexpected oauth call: %+v", feishuProvider)
		}
		if identity.Provider != commonauth.ProviderFeishu || identity.OpenID != "ou_123" ||
			identity.UnionID != "on_456" || identity.TenantKey != "tk_789" ||
			identity.DisplayName != "张三" || identity.AvatarURL != "https://example.com/a.png" ||
			identity.Email != "zhangsan@example.com" {
			t.Fatalf("unexpected OAuthIdentity: %+v", identity)
		}
	})

	t.Run("validates callback params and allowlist before calling upstream", func(t *testing.T) {
		feishuProvider := &stubOAuthProvider{provider: commonauth.ProviderFeishu}
		svc, _ := NewService(&stubAuthDomainService{}, discardLogger(), baseOpts, feishuProvider)

		invalidInputs := []FeishuCallbackInput{
			{Code: "", State: "s", RedirectURI: "http://localhost:5173/auth/lark/callback"},
			{Code: " code_abc ", State: "s", RedirectURI: "http://localhost:5173/auth/lark/callback"},
			{Code: "bad code", State: "s", RedirectURI: "http://localhost:5173/auth/lark/callback"},
			{Code: "c", State: "s", RedirectURI: "not-a-valid-url"},
			{Code: "c", State: "s", RedirectURI: "https://example.com/auth/lark/callback?extra=1"},
		}
		for _, in := range invalidInputs {
			_, err := svc.ExchangeFeishuCode(context.Background(), in)
			assertAppError(t, err, http.StatusBadRequest, apperr.CodeAuthInvalidParams)
		}

		_, err := svc.ExchangeFeishuCode(context.Background(), FeishuCallbackInput{
			Code:        "c",
			State:       "s",
			RedirectURI: "https://evil.example.com/auth/lark/callback",
		})
		assertAppError(t, err, http.StatusBadRequest, apperr.CodeAuthRedirectURIMismatch)

		if feishuProvider.calls != 0 {
			t.Fatalf("upstream should not be called on invalid input, got %d calls", feishuProvider.calls)
		}
	})

	t.Run("maps upstream errors, missing provider, and mismatched provider", func(t *testing.T) {
		svcNoProvider, _ := NewService(&stubAuthDomainService{}, discardLogger(), baseOpts)
		_, err := svcNoProvider.ExchangeFeishuCode(context.Background(), FeishuCallbackInput{
			Code: "c1", State: "s1", RedirectURI: "http://localhost:5173/auth/lark/callback",
		})
		assertAppError(t, err, http.StatusInternalServerError, apperr.CodeInternalError)

		cases := []struct {
			name       string
			exchange   error
			wantStatus int
			wantCode   string
		}{
			{"invalid code", domainauth.ErrInvalidCode, http.StatusUnauthorized, apperr.CodeAuthInvalidCode},
			{"not configured", domainauth.ErrProviderNotConfigured, http.StatusInternalServerError, apperr.CodeInternalError},
			{"provider unavailable", domainauth.ErrProviderUnavailable, http.StatusBadGateway, apperr.CodeAuthProviderError},
			{"invalid oauth identity", domainauth.ErrInvalidOAuthIdentity, http.StatusBadGateway, apperr.CodeAuthProviderError},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				svc, _ := NewService(
					&stubAuthDomainService{},
					discardLogger(),
					baseOpts,
					&stubOAuthProvider{provider: commonauth.ProviderFeishu, err: tc.exchange},
				)
				_, err := svc.ExchangeFeishuCode(context.Background(), FeishuCallbackInput{
					Code: "c1", State: "s1", RedirectURI: "http://localhost:5173/auth/lark/callback",
				})
				assertAppError(t, err, tc.wantStatus, tc.wantCode)
			})
		}

		svcMismatch, _ := NewService(
			&stubAuthDomainService{},
			discardLogger(),
			baseOpts,
			&stubOAuthProvider{
				provider: commonauth.ProviderFeishu,
				identity: domainauth.OAuthIdentity{Provider: commonauth.ProviderWechat, OpenID: "ou_1"},
			},
		)
		_, err = svcMismatch.ExchangeFeishuCode(context.Background(), FeishuCallbackInput{
			Code: "c1", State: "s1", RedirectURI: "http://localhost:5173/auth/lark/callback",
		})
		assertAppError(t, err, http.StatusBadGateway, apperr.CodeAuthProviderError)
	})
}

func TestSessionLifecycle(t *testing.T) {
	fixedNow := time.Date(2026, 12, 10, 15, 0, 0, 0, time.UTC)
	ttl := 7 * 24 * time.Hour
	baseOpts := Options{
		SessionTTL: ttl,
		Now:        func() time.Time { return fixedNow },
	}

	t.Run("IssueSession creates session and maps errors", func(t *testing.T) {
		domainSvc := &stubAuthDomainService{}
		svc, _ := NewService(domainSvc, discardLogger(), baseOpts)

		sess, err := svc.IssueSession(context.Background(), "usr_01", commonauth.ProviderFeishu)
		if err != nil {
			t.Fatalf("IssueSession() unexpected error: %v", err)
		}
		if sess.ID != "sid_issued_123" || sess.UserID != "usr_01" || sess.Provider != commonauth.ProviderFeishu ||
			!sess.CreatedAt.Equal(fixedNow) || sess.MaxAge != ttl {
			t.Fatalf("unexpected issued session: %+v", sess)
		}
		if domainSvc.issuedTTL != ttl || !domainSvc.issuedNow.Equal(fixedNow) {
			t.Fatalf("unexpected domain issue args: ttl=%v now=%v", domainSvc.issuedTTL, domainSvc.issuedNow)
		}

		svcInvalid, _ := NewService(&stubAuthDomainService{issueErr: domainauth.ErrInvalidSession}, discardLogger(), baseOpts)
		_, err = svcInvalid.IssueSession(context.Background(), "", commonauth.ProviderFeishu)
		assertAppError(t, err, http.StatusBadRequest, apperr.CodeAuthInvalidParams)

		svcInternal, _ := NewService(&stubAuthDomainService{issueErr: errors.New("redis down")}, discardLogger(), baseOpts)
		_, err = svcInternal.IssueSession(context.Background(), "usr_01", commonauth.ProviderFeishu)
		assertAppError(t, err, http.StatusInternalServerError, apperr.CodeInternalError)
	})

	t.Run("VerifySession returns session or maps errors", func(t *testing.T) {
		validSession, _ := domainauth.NewSession("sid_ok", "usr_01", commonauth.ProviderFeishu, fixedNow)
		domainSvc := &stubAuthDomainService{verifiedSession: validSession}
		svc, _ := NewService(domainSvc, discardLogger(), baseOpts)

		sess, err := svc.VerifySession(context.Background(), "sid_ok")
		if err != nil {
			t.Fatalf("VerifySession() unexpected error: %v", err)
		}
		if sess.ID != "sid_ok" || sess.UserID != "usr_01" || sess.Provider != commonauth.ProviderFeishu || !sess.CreatedAt.Equal(fixedNow) {
			t.Fatalf("unexpected verified session: %+v", sess)
		}

		svcMissing, _ := NewService(&stubAuthDomainService{verifyErr: domainauth.ErrSessionNotFound}, discardLogger(), baseOpts)
		_, err = svcMissing.VerifySession(context.Background(), "sid_missing")
		assertAppError(t, err, http.StatusUnauthorized, apperr.CodeAuthUnauthorized)

		var buf bytes.Buffer
		logger := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo}))
		svcCanceled, _ := NewService(&stubAuthDomainService{verifyErr: context.Canceled}, logger, baseOpts)
		_, err = svcCanceled.VerifySession(context.Background(), "sid_ok")
		assertAppError(t, err, http.StatusInternalServerError, apperr.CodeInternalError)
		if strings.Contains(buf.String(), "level=ERROR") {
			t.Fatalf("expected no ERROR log for context.Canceled, got %q", buf.String())
		}
	})

	t.Run("RevokeSession delegates and maps store errors", func(t *testing.T) {
		domainOK := &stubAuthDomainService{}
		svcOK, _ := NewService(domainOK, discardLogger(), baseOpts)
		if err := svcOK.RevokeSession(context.Background(), "sid_logout"); err != nil {
			t.Fatalf("RevokeSession() unexpected error: %v", err)
		}
		if domainOK.revokeCalls != 1 || domainOK.revokedID != "sid_logout" {
			t.Fatalf("unexpected revoke call: calls=%d id=%q", domainOK.revokeCalls, domainOK.revokedID)
		}

		svcErr, _ := NewService(&stubAuthDomainService{revokeErr: errors.New("redis down")}, discardLogger(), baseOpts)
		assertAppError(t, svcErr.RevokeSession(context.Background(), "sid_logout"), http.StatusInternalServerError, apperr.CodeInternalError)
	})
}
