package auth

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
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
	issuedProfile domainauth.SessionProfile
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
	profile domainauth.SessionProfile,
	ttl time.Duration,
	now time.Time,
) (*domainauth.Session, error) {
	s.issueCalls++
	s.issuedUserID = userID
	s.issuedProfile = profile
	s.issuedTTL = ttl
	s.issuedNow = now
	if s.issueErr != nil {
		return nil, s.issueErr
	}
	if s.issuedSession != nil {
		return s.issuedSession, nil
	}
	return domainauth.NewSession("sid_issued_123", userID, provider, profile, now)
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
	if _, err := NewService(domainSvc, discardLogger(), Options{
		SessionTTL:         24 * time.Hour,
		FeishuAuthorizeURL: "http://passport.feishu.cn/suite/passport/oauth/authorize",
	}); err == nil {
		t.Fatal("expected error for non-https FeishuAuthorizeURL")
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

func TestPrepareFeishuAuthorize(t *testing.T) {
	t.Run("builds gotoUrl with configured appID, redirectUri, and generated state", func(t *testing.T) {
		svc, err := NewService(
			&stubAuthDomainService{},
			discardLogger(),
			Options{
				SessionTTL:                24 * time.Hour,
				OAuthStateTTL:             10 * time.Minute,
				FeishuAppID:               "cli_test_app",
				FeishuAuthorizeURL:        "https://passport.feishu.cn/suite/passport/oauth/authorize",
				FeishuAllowedRedirectURIs: []string{"http://localhost:5173/api/auth/lark/callback"},
				OAuthStateGenerator:       func() (string, error) { return "fixed_state_123", nil },
			},
			&stubOAuthProvider{provider: commonauth.ProviderFeishu},
		)
		if err != nil {
			t.Fatalf("NewService() unexpected error: %v", err)
		}

		resp, err := svc.PrepareFeishuAuthorize(context.Background(), FeishuAuthorizeReq{})
		if err != nil {
			t.Fatalf("PrepareFeishuAuthorize() unexpected error: %v", err)
		}
		if resp.State != "fixed_state_123" || resp.MaxAge != 10*time.Minute {
			t.Fatalf("unexpected authorize meta: state=%q maxAge=%v", resp.State, resp.MaxAge)
		}

		parsed, err := url.Parse(resp.GotoURL)
		if err != nil {
			t.Fatalf("url.Parse(gotoUrl) failed: %v", err)
		}
		q := parsed.Query()
		if q.Get("client_id") != "cli_test_app" ||
			q.Get("redirect_uri") != "http://localhost:5173/api/auth/lark/callback" ||
			q.Get("response_type") != "code" ||
			q.Get("state") != "fixed_state_123" {
			t.Fatalf("unexpected gotoUrl query: %s", resp.GotoURL)
		}
	})

	t.Run("returns 503 AUTH_PROVIDER_UNCONFIGURED when feishu config is incomplete", func(t *testing.T) {
		svc, _ := NewService(
			&stubAuthDomainService{},
			discardLogger(),
			Options{SessionTTL: 24 * time.Hour},
			&stubOAuthProvider{provider: commonauth.ProviderFeishu},
		)
		_, err := svc.PrepareFeishuAuthorize(context.Background(), FeishuAuthorizeReq{})
		assertAppError(t, err, http.StatusServiceUnavailable, apperr.CodeAuthProviderUnconfigured)
	})

	t.Run("returns 500 when state generator fails", func(t *testing.T) {
		svc, _ := NewService(
			&stubAuthDomainService{},
			discardLogger(),
			Options{
				SessionTTL:                24 * time.Hour,
				FeishuAppID:               "cli_test_app",
				FeishuAllowedRedirectURIs: []string{"http://localhost:5173/api/auth/lark/callback"},
				OAuthStateGenerator:       func() (string, error) { return "", errors.New("entropy down") },
			},
			&stubOAuthProvider{provider: commonauth.ProviderFeishu},
		)
		_, err := svc.PrepareFeishuAuthorize(context.Background(), FeishuAuthorizeReq{})
		assertAppError(t, err, http.StatusInternalServerError, apperr.CodeInternalError)
	})
}

func TestExchangeFeishuCode(t *testing.T) {
	baseOpts := Options{
		SessionTTL:                24 * time.Hour,
		FeishuAllowedRedirectURIs: []string{"http://localhost:5173/api/auth/lark/callback"},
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
		rawSvc, err := NewService(&stubAuthDomainService{}, discardLogger(), baseOpts, feishuProvider)
		if err != nil {
			t.Fatalf("NewService() unexpected error: %v", err)
		}
		svc := rawSvc.(*service)

		identity, err := svc.exchangeFeishuCode(context.Background(), FeishuCallbackReq{
			Code:        "code_abc",
			State:       "state_xyz",
			RedirectURI: "http://localhost:5173/api/auth/lark/callback",
		})
		if err != nil {
			t.Fatalf("exchangeFeishuCode() unexpected error: %v", err)
		}
		if feishuProvider.calls != 1 || feishuProvider.gotCode != "code_abc" || feishuProvider.gotRedirectURI != "http://localhost:5173/api/auth/lark/callback" {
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
		rawSvc, _ := NewService(&stubAuthDomainService{}, discardLogger(), baseOpts, feishuProvider)
		svc := rawSvc.(*service)

		invalidInputs := []FeishuCallbackReq{
			{Code: "", State: "s", RedirectURI: "http://localhost:5173/api/auth/lark/callback"},
			{Code: " code_abc ", State: "s", RedirectURI: "http://localhost:5173/api/auth/lark/callback"},
			{Code: "bad code", State: "s", RedirectURI: "http://localhost:5173/api/auth/lark/callback"},
			{Code: "c", State: "s", RedirectURI: "not-a-valid-url"},
			{Code: "c", State: "s", RedirectURI: "https://example.com/api/auth/lark/callback?extra=1"},
		}
		for _, in := range invalidInputs {
			_, err := svc.exchangeFeishuCode(context.Background(), in)
			assertAppError(t, err, http.StatusBadRequest, apperr.CodeAuthInvalidParams)
		}

		_, err := svc.exchangeFeishuCode(context.Background(), FeishuCallbackReq{
			Code:        "c",
			State:       "s",
			RedirectURI: "https://evil.example.com/api/auth/lark/callback",
		})
		assertAppError(t, err, http.StatusBadRequest, apperr.CodeAuthRedirectURIMismatch)

		if feishuProvider.calls != 0 {
			t.Fatalf("upstream should not be called on invalid input, got %d calls", feishuProvider.calls)
		}
	})

	t.Run("maps upstream errors, missing provider, and mismatched provider", func(t *testing.T) {
		rawNoProvider, _ := NewService(&stubAuthDomainService{}, discardLogger(), baseOpts)
		svcNoProvider := rawNoProvider.(*service)
		_, err := svcNoProvider.exchangeFeishuCode(context.Background(), FeishuCallbackReq{
			Code: "c1", State: "s1", RedirectURI: "http://localhost:5173/api/auth/lark/callback",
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
				rawSvc, _ := NewService(
					&stubAuthDomainService{},
					discardLogger(),
					baseOpts,
					&stubOAuthProvider{provider: commonauth.ProviderFeishu, err: tc.exchange},
				)
				svc := rawSvc.(*service)
				_, err := svc.exchangeFeishuCode(context.Background(), FeishuCallbackReq{
					Code: "c1", State: "s1", RedirectURI: "http://localhost:5173/api/auth/lark/callback",
				})
				assertAppError(t, err, tc.wantStatus, tc.wantCode)
			})
		}

		rawMismatch, _ := NewService(
			&stubAuthDomainService{},
			discardLogger(),
			baseOpts,
			&stubOAuthProvider{
				provider: commonauth.ProviderFeishu,
				identity: domainauth.OAuthIdentity{Provider: commonauth.ProviderWechat, OpenID: "ou_1"},
			},
		)
		svcMismatch := rawMismatch.(*service)
		_, err = svcMismatch.exchangeFeishuCode(context.Background(), FeishuCallbackReq{
			Code: "c1", State: "s1", RedirectURI: "http://localhost:5173/api/auth/lark/callback",
		})
		assertAppError(t, err, http.StatusBadGateway, apperr.CodeAuthProviderError)
	})
}

func TestGetCurrentUser(t *testing.T) {
	svc, _ := NewService(&stubAuthDomainService{}, discardLogger(), Options{SessionTTL: time.Hour})

	ctx := commonauth.WithSession(context.Background(), commonauth.SessionContext{
		SessionID:   "sid_1",
		UserID:      "usr_01",
		Provider:    commonauth.ProviderFeishu,
		DisplayName: "张三",
		AvatarURL:   "https://example.com/a.png",
		Email:       "zhangsan@example.com",
	})
	resp, err := svc.GetCurrentUser(ctx, CurrentUserReq{})
	if err != nil {
		t.Fatalf("GetCurrentUser() unexpected error: %v", err)
	}
	if resp.User.ID != "usr_01" || resp.User.Name != "张三" || resp.User.Provider != commonauth.ProviderFeishu ||
		resp.User.AvatarURL != "https://example.com/a.png" || resp.User.Email != "zhangsan@example.com" {
		t.Fatalf("unexpected CurrentUserResp: %+v", resp)
	}

	ctxEmptyName := commonauth.WithSession(context.Background(), commonauth.SessionContext{
		SessionID: "sid_2",
		UserID:    "usr_02",
		Provider:  commonauth.ProviderFeishu,
	})
	respFallback, err := svc.GetCurrentUser(ctxEmptyName, CurrentUserReq{})
	if err != nil {
		t.Fatalf("GetCurrentUser(empty name) unexpected error: %v", err)
	}
	if respFallback.User.Name != defaultFeishuUserName {
		t.Fatalf("expected fallback display name %q, got %q", defaultFeishuUserName, respFallback.User.Name)
	}

	ctxEmptyWechatName := commonauth.WithSession(context.Background(), commonauth.SessionContext{
		SessionID: "sid_3",
		UserID:    "usr_03",
		Provider:  commonauth.ProviderWechat,
	})
	respWechatFallback, err := svc.GetCurrentUser(ctxEmptyWechatName, CurrentUserReq{})
	if err != nil {
		t.Fatalf("GetCurrentUser(empty wechat name) unexpected error: %v", err)
	}
	if respWechatFallback.User.Name != defaultWechatUserName {
		t.Fatalf("expected fallback display name %q, got %q", defaultWechatUserName, respWechatFallback.User.Name)
	}

	_, err = svc.GetCurrentUser(context.Background(), CurrentUserReq{})
	assertAppError(t, err, http.StatusUnauthorized, apperr.CodeAuthUnauthorized)
}

func TestSessionLifecycle(t *testing.T) {
	fixedNow := time.Date(2026, 12, 10, 15, 0, 0, 0, time.UTC)
	ttl := 7 * 24 * time.Hour
	baseOpts := Options{
		SessionTTL: ttl,
		Now:        func() time.Time { return fixedNow },
	}

	t.Run("IssueSession creates session with profile and maps errors", func(t *testing.T) {
		domainSvc := &stubAuthDomainService{}
		svc, _ := NewService(domainSvc, discardLogger(), baseOpts)

		sess, err := svc.IssueSession(context.Background(), IssueSessionReq{
			UserID:      "usr_01",
			Provider:    commonauth.ProviderFeishu,
			DisplayName: "张三",
			AvatarURL:   "https://example.com/a.png",
			Email:       "zhangsan@example.com",
		})
		if err != nil {
			t.Fatalf("IssueSession() unexpected error: %v", err)
		}
		if sess.ID != "sid_issued_123" || sess.UserID != "usr_01" || sess.Provider != commonauth.ProviderFeishu ||
			sess.DisplayName != "张三" || sess.AvatarURL != "https://example.com/a.png" || sess.Email != "zhangsan@example.com" ||
			!sess.CreatedAt.Equal(fixedNow) || sess.MaxAge != ttl {
			t.Fatalf("unexpected issued session: %+v", sess)
		}
		if domainSvc.issuedTTL != ttl || !domainSvc.issuedNow.Equal(fixedNow) {
			t.Fatalf("unexpected domain issue args: ttl=%v now=%v", domainSvc.issuedTTL, domainSvc.issuedNow)
		}

		svcInvalid, _ := NewService(&stubAuthDomainService{issueErr: domainauth.ErrInvalidSession}, discardLogger(), baseOpts)
		_, err = svcInvalid.IssueSession(context.Background(), IssueSessionReq{UserID: "", Provider: commonauth.ProviderFeishu})
		assertAppError(t, err, http.StatusBadRequest, apperr.CodeAuthInvalidParams)

		svcInternal, _ := NewService(&stubAuthDomainService{issueErr: errors.New("redis down")}, discardLogger(), baseOpts)
		_, err = svcInternal.IssueSession(context.Background(), IssueSessionReq{UserID: "usr_01", Provider: commonauth.ProviderFeishu})
		assertAppError(t, err, http.StatusInternalServerError, apperr.CodeInternalError)
	})

	t.Run("VerifySession returns session with profile or maps errors", func(t *testing.T) {
		validSession, _ := domainauth.NewSession("sid_ok", "usr_01", commonauth.ProviderFeishu, domainauth.SessionProfile{
			DisplayName: "张三",
			AvatarURL:   "https://example.com/a.png",
			Email:       "zhangsan@example.com",
		}, fixedNow)
		domainSvc := &stubAuthDomainService{verifiedSession: validSession}
		svc, _ := NewService(domainSvc, discardLogger(), baseOpts)

		sess, err := svc.VerifySession(context.Background(), VerifySessionReq{SessionID: "sid_ok"})
		if err != nil {
			t.Fatalf("VerifySession() unexpected error: %v", err)
		}
		if sess.ID != "sid_ok" || sess.UserID != "usr_01" || sess.Provider != commonauth.ProviderFeishu ||
			sess.DisplayName != "张三" || sess.AvatarURL != "https://example.com/a.png" || sess.Email != "zhangsan@example.com" ||
			!sess.CreatedAt.Equal(fixedNow) {
			t.Fatalf("unexpected verified session: %+v", sess)
		}

		svcMissing, _ := NewService(&stubAuthDomainService{verifyErr: domainauth.ErrSessionNotFound}, discardLogger(), baseOpts)
		_, err = svcMissing.VerifySession(context.Background(), VerifySessionReq{SessionID: "sid_missing"})
		assertAppError(t, err, http.StatusUnauthorized, apperr.CodeAuthUnauthorized)

		var buf bytes.Buffer
		logger := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo}))
		svcCanceled, _ := NewService(&stubAuthDomainService{verifyErr: context.Canceled}, logger, baseOpts)
		_, err = svcCanceled.VerifySession(context.Background(), VerifySessionReq{SessionID: "sid_ok"})
		assertAppError(t, err, http.StatusInternalServerError, apperr.CodeInternalError)
		if strings.Contains(buf.String(), "level=ERROR") {
			t.Fatalf("expected no ERROR log for context.Canceled, got %q", buf.String())
		}
	})

	t.Run("RevokeSession delegates and maps store errors", func(t *testing.T) {
		domainOK := &stubAuthDomainService{}
		svcOK, _ := NewService(domainOK, discardLogger(), baseOpts)
		if _, err := svcOK.RevokeSession(context.Background(), RevokeSessionReq{SessionID: "sid_logout"}); err != nil {
			t.Fatalf("RevokeSession() unexpected error: %v", err)
		}
		if domainOK.revokeCalls != 1 || domainOK.revokedID != "sid_logout" {
			t.Fatalf("unexpected revoke call: calls=%d id=%q", domainOK.revokeCalls, domainOK.revokedID)
		}

		ctxWithSID := commonauth.WithSession(context.Background(), commonauth.SessionContext{SessionID: "sid_from_ctx"})
		if _, err := svcOK.RevokeSession(ctxWithSID, RevokeSessionReq{}); err != nil {
			t.Fatalf("RevokeSession(from ctx) unexpected error: %v", err)
		}
		if domainOK.revokeCalls != 2 || domainOK.revokedID != "sid_from_ctx" {
			t.Fatalf("expected revoke from ctx sid, got calls=%d id=%q", domainOK.revokeCalls, domainOK.revokedID)
		}

		svcErr, _ := NewService(&stubAuthDomainService{revokeErr: errors.New("redis down")}, discardLogger(), baseOpts)
		_, err := svcErr.RevokeSession(context.Background(), RevokeSessionReq{SessionID: "sid_logout"})
		assertAppError(t, err, http.StatusInternalServerError, apperr.CodeInternalError)
	})
}

func TestLoginWithFeishu(t *testing.T) {
	fixedNow := time.Date(2026, 12, 10, 15, 30, 0, 0, time.UTC)
	ttl := 7 * 24 * time.Hour

	t.Run("validates state, uses default configured redirectUri, persists profile snapshot, and returns user", func(t *testing.T) {
		domainSvc := &stubAuthDomainService{}
		feishuProvider := &stubOAuthProvider{
			provider: commonauth.ProviderFeishu,
			identity: domainauth.OAuthIdentity{
				Provider:    commonauth.ProviderFeishu,
				OpenID:      "ou_secret_open_id",
				UnionID:     "on_secret_union_id",
				TenantKey:   "tk_secret_tenant",
				DisplayName: "张三",
				AvatarURL:   "https://example.com/avatar.png",
				Email:       "zhangsan@example.com",
			},
		}

		svc, err := NewService(
			domainSvc,
			discardLogger(),
			Options{
				SessionTTL:                ttl,
				FeishuAllowedRedirectURIs: []string{"http://localhost:5173/api/auth/lark/callback"},
				Now:                       func() time.Time { return fixedNow },
			},
			feishuProvider,
		)
		if err != nil {
			t.Fatalf("NewService() unexpected error: %v", err)
		}

		res, err := svc.LoginWithFeishu(context.Background(), FeishuCallbackReq{
			Code:          "code_ok",
			State:         "state_ok",
			ExpectedState: "state_ok",
		})
		if err != nil {
			t.Fatalf("LoginWithFeishu() unexpected error: %v", err)
		}

		if feishuProvider.gotRedirectURI != "http://localhost:5173/api/auth/lark/callback" {
			t.Fatalf("expected default configured redirectUri, got %q", feishuProvider.gotRedirectURI)
		}
		if res.User.ID == "" || res.User.ID == "ou_secret_open_id" {
			t.Fatalf("expected generated snowflake user ID, got %q", res.User.ID)
		}
		if res.User.Name != "张三" || res.User.Provider != commonauth.ProviderFeishu ||
			res.User.AvatarURL != "https://example.com/avatar.png" || res.User.Email != "zhangsan@example.com" {
			t.Fatalf("unexpected AuthenticatedUser: %+v", res.User)
		}
		if res.SessionID != "sid_issued_123" || res.MaxAge != ttl {
			t.Fatalf("unexpected login session result: sid=%q maxAge=%v", res.SessionID, res.MaxAge)
		}
		if domainSvc.issueCalls != 1 || domainSvc.issuedUserID != res.User.ID ||
			domainSvc.issuedProfile.DisplayName != "张三" ||
			domainSvc.issuedProfile.AvatarURL != "https://example.com/avatar.png" ||
			domainSvc.issuedProfile.Email != "zhangsan@example.com" {
			t.Fatalf("session issued with unexpected profile: userID=%q profile=%+v", domainSvc.issuedUserID, domainSvc.issuedProfile)
		}
	})

	t.Run("rejects provider error and mismatched state before calling upstream", func(t *testing.T) {
		feishuProvider := &stubOAuthProvider{provider: commonauth.ProviderFeishu}
		svc, _ := NewService(
			&stubAuthDomainService{},
			discardLogger(),
			Options{
				SessionTTL:                ttl,
				FeishuAllowedRedirectURIs: []string{"http://localhost:5173/api/auth/lark/callback"},
			},
			feishuProvider,
		)

		_, err := svc.LoginWithFeishu(context.Background(), FeishuCallbackReq{
			ProviderError: "access_denied",
		})
		assertAppError(t, err, http.StatusBadRequest, apperr.CodeAuthCancelled)

		for _, tc := range []FeishuCallbackReq{
			{Code: "c1", State: "state_a", ExpectedState: ""},
			{Code: "c1", State: "", ExpectedState: "state_a"},
			{Code: "c1", State: "state_a", ExpectedState: "state_b"},
		} {
			_, err := svc.LoginWithFeishu(context.Background(), tc)
			assertAppError(t, err, http.StatusBadRequest, apperr.CodeAuthStateInvalid)
		}

		if feishuProvider.calls != 0 {
			t.Fatalf("upstream must not be called when provider error or state invalid, got %d", feishuProvider.calls)
		}
	})

	t.Run("falls back to default display name when feishu returns empty name", func(t *testing.T) {
		svc, _ := NewService(
			&stubAuthDomainService{},
			discardLogger(),
			Options{
				SessionTTL:                ttl,
				FeishuAllowedRedirectURIs: []string{"http://localhost:5173/api/auth/lark/callback"},
				UserIDGenerator:           func() (string, error) { return "100001", nil },
			},
			&stubOAuthProvider{
				provider: commonauth.ProviderFeishu,
				identity: domainauth.OAuthIdentity{
					Provider: commonauth.ProviderFeishu,
					OpenID:   "ou_noname",
				},
			},
		)

		res, err := svc.LoginWithFeishu(context.Background(), FeishuCallbackReq{
			Code:          "code_ok",
			State:         "state_ok",
			ExpectedState: "state_ok",
		})
		if err != nil {
			t.Fatalf("LoginWithFeishu() unexpected error: %v", err)
		}
		if res.User.ID != "100001" || res.User.Name != defaultFeishuUserName {
			t.Fatalf("unexpected fallback user: %+v", res.User)
		}
	})

	t.Run("maps snowflake generator error or invalid userID to 500 without issuing session", func(t *testing.T) {
		domainSvc := &stubAuthDomainService{}
		svc, _ := NewService(
			domainSvc,
			discardLogger(),
			Options{
				SessionTTL:                ttl,
				FeishuAllowedRedirectURIs: []string{"http://localhost:5173/api/auth/lark/callback"},
				UserIDGenerator:           func() (string, error) { return "", errors.New("clock rollback") },
			},
			&stubOAuthProvider{
				provider: commonauth.ProviderFeishu,
				identity: domainauth.OAuthIdentity{Provider: commonauth.ProviderFeishu, OpenID: "ou_1"},
			},
		)

		_, err := svc.LoginWithFeishu(context.Background(), FeishuCallbackReq{
			Code:          "code_ok",
			State:         "state_ok",
			ExpectedState: "state_ok",
		})
		assertAppError(t, err, http.StatusInternalServerError, apperr.CodeInternalError)
		if domainSvc.issueCalls != 0 {
			t.Fatal("session must not be issued when userID generation fails")
		}

		domainInvalidID := &stubAuthDomainService{}
		svcInvalidID, _ := NewService(
			domainInvalidID,
			discardLogger(),
			Options{
				SessionTTL:                ttl,
				FeishuAllowedRedirectURIs: []string{"http://localhost:5173/api/auth/lark/callback"},
				UserIDGenerator:           func() (string, error) { return " bad id ", nil },
			},
			&stubOAuthProvider{
				provider: commonauth.ProviderFeishu,
				identity: domainauth.OAuthIdentity{Provider: commonauth.ProviderFeishu, OpenID: "ou_1"},
			},
		)
		_, err = svcInvalidID.LoginWithFeishu(context.Background(), FeishuCallbackReq{
			Code:          "code_ok",
			State:         "state_ok",
			ExpectedState: "state_ok",
		})
		assertAppError(t, err, http.StatusInternalServerError, apperr.CodeInternalError)
		if domainInvalidID.issueCalls != 0 {
			t.Fatal("session must not be issued when generated userID is invalid")
		}
	})
}
