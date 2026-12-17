package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shanglihong/wasteland/backend/src/api"
	appauth "github.com/shanglihong/wasteland/backend/src/application/auth"
	"github.com/shanglihong/wasteland/backend/src/common/apperr"
	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
)

type stubAuthAppService struct {
	authorizeResult appauth.FeishuAuthorizeResp
	authorizeErr    error
	authorizeCalls  int

	loginResult appauth.FeishuLoginResp
	loginErr    error
	loginCalls  int
	gotLoginIn  appauth.FeishuCallbackReq

	revokeErr   error
	revokeCalls int
	gotRevokeID string
}

func (s *stubAuthAppService) PrepareFeishuAuthorize(_ context.Context, _ appauth.FeishuAuthorizeReq) (appauth.FeishuAuthorizeResp, error) {
	s.authorizeCalls++
	return s.authorizeResult, s.authorizeErr
}

func (s *stubAuthAppService) LoginWithFeishu(_ context.Context, req appauth.FeishuCallbackReq) (appauth.FeishuLoginResp, error) {
	s.loginCalls++
	s.gotLoginIn = req
	return s.loginResult, s.loginErr
}

func (s *stubAuthAppService) IssueSession(_ context.Context, _ appauth.IssueSessionReq) (appauth.Session, error) {
	return appauth.Session{}, nil
}

func (s *stubAuthAppService) VerifySession(_ context.Context, _ appauth.VerifySessionReq) (appauth.Session, error) {
	return appauth.Session{}, nil
}

func (s *stubAuthAppService) RevokeSession(_ context.Context, req appauth.RevokeSessionReq) (appauth.RevokeSessionResp, error) {
	s.revokeCalls++
	s.gotRevokeID = req.SessionID
	return appauth.RevokeSessionResp{}, s.revokeErr
}

func newTestAuthRouter(t *testing.T, svc appauth.Service, cookieCfg CookieConfig) *gin.Engine {
	t.Helper()
	handler, err := NewHandler(svc, cookieCfg)
	if err != nil {
		t.Fatalf("NewHandler() unexpected error: %v", err)
	}
	router, err := api.NewRouter(gin.TestMode, nil, handler)
	if err != nil {
		t.Fatalf("NewRouter() unexpected error: %v", err)
	}
	return router
}

func TestNewHandlerValidation(t *testing.T) {
	validCfg := CookieConfig{Name: "wasteland_session"}
	if _, err := NewHandler(nil, validCfg); err == nil {
		t.Fatal("NewHandler(nil, validCfg) expected error, got nil")
	}
	if _, err := NewHandler(&stubAuthAppService{}, CookieConfig{Name: ""}); err == nil {
		t.Fatal("NewHandler(svc, empty cookie name) expected error, got nil")
	}
}

func TestHandlerLarkAuthorize(t *testing.T) {
	t.Run("sets oauth state cookie and returns gotoUrl without leaking state field", func(t *testing.T) {
		svc := &stubAuthAppService{
			authorizeResult: appauth.FeishuAuthorizeResp{
				GotoURL: "https://passport.feishu.cn/suite/passport/oauth/authorize?client_id=cli_1&state=state_secret_1",
				State:   "state_secret_1",
				MaxAge:  10 * time.Minute,
			},
		}
		router := newTestAuthRouter(t, svc, CookieConfig{Name: "wasteland_session", Secure: true})

		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, LarkAuthorizePath, nil))

		if rec.Code != http.StatusOK {
			t.Fatalf("POST %s status = %d, want 200, body=%s", LarkAuthorizePath, rec.Code, rec.Body.String())
		}
		if rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("Cache-Control = %q, want no-store", rec.Header().Get("Cache-Control"))
		}

		setCookie := rec.Header().Get("Set-Cookie")
		for _, want := range []string{
			"wasteland_oauth_state=state_secret_1",
			"Path=/api/auth/lark/callback",
			"Max-Age=600",
			"HttpOnly",
			"Secure",
			"SameSite=Lax",
		} {
			if !strings.Contains(setCookie, want) {
				t.Fatalf("Set-Cookie = %q, missing %q", setCookie, want)
			}
		}

		var decoded struct {
			Code string         `json:"code"`
			Data map[string]any `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &decoded); err != nil {
			t.Fatalf("json.Unmarshal() failed: %v", err)
		}
		if decoded.Code != api.CodeOK || decoded.Data["gotoUrl"] != svc.authorizeResult.GotoURL || len(decoded.Data) != 1 {
			t.Fatalf("unexpected authorize response: %+v", decoded)
		}
	})

	t.Run("maps unconfigured error to 503 without setting cookie", func(t *testing.T) {
		svc := &stubAuthAppService{
			authorizeErr: apperr.Of(apperr.KindAuthProviderUnconfigured, nil),
		}
		router := newTestAuthRouter(t, svc, CookieConfig{Name: "wasteland_session"})

		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, LarkAuthorizePath, nil))
		if rec.Code != http.StatusServiceUnavailable || rec.Header().Get("Set-Cookie") != "" {
			t.Fatalf("status=%d cookie=%q", rec.Code, rec.Header().Get("Set-Cookie"))
		}
		var body api.ResponseErr
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("json.Unmarshal() failed: %v", err)
		}
		if body.Code != apperr.CodeAuthProviderUnconfigured {
			t.Fatalf("unexpected error body: %+v", body)
		}
	})
}

func TestHandlerLarkCallback(t *testing.T) {
	t.Run("clears state cookie, sets session cookie, and redirects 302 to home on success", func(t *testing.T) {
		svc := &stubAuthAppService{
			loginResult: appauth.FeishuLoginResp{
				User: appauth.AuthenticatedUser{
					ID:        "123456789012345",
					Name:      "张三",
					Provider:  commonauth.ProviderFeishu,
					AvatarURL: "https://s1-imfile.feishucdn.com/avatar.png",
					Email:     "zhangsan@example.com",
				},
				SessionID: "sid_feishu_ok",
				MaxAge:    7 * 24 * time.Hour,
			},
		}
		router := newTestAuthRouter(t, svc, CookieConfig{Name: "wasteland_session", Secure: true})

		req := httptest.NewRequest(http.MethodGet, LarkCallbackPath+"?code=feishu_code_1&state=csrf_state_1", nil)
		req.AddCookie(&http.Cookie{Name: DefaultOAuthStateCookieName, Value: "csrf_state_1"})
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusFound {
			t.Fatalf("GET %s status = %d, want 302", LarkCallbackPath, rec.Code)
		}
		if loc := rec.Header().Get("Location"); loc != "/" {
			t.Fatalf("Location = %q, want /", loc)
		}
		if rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("Cache-Control = %q, want no-store", rec.Header().Get("Cache-Control"))
		}
		if svc.loginCalls != 1 || svc.gotLoginIn.Code != "feishu_code_1" ||
			svc.gotLoginIn.State != "csrf_state_1" || svc.gotLoginIn.ExpectedState != "csrf_state_1" {
			t.Fatalf("unexpected login call: calls=%d input=%+v", svc.loginCalls, svc.gotLoginIn)
		}

		cookies := rec.Header().Values("Set-Cookie")
		joined := strings.Join(cookies, "\n")
		for _, want := range []string{
			"wasteland_oauth_state=; Path=/api/auth/lark/callback; Max-Age=0",
			"wasteland_session=sid_feishu_ok",
			"Path=/",
			"Max-Age=604800",
			"HttpOnly",
			"Secure",
			"SameSite=Lax",
		} {
			if !strings.Contains(joined, want) {
				t.Fatalf("Set-Cookie headers = %q, missing %q", joined, want)
			}
		}
		if svc.revokeCalls != 0 {
			t.Fatalf("expected no revoke call without prior session cookie, got %d", svc.revokeCalls)
		}
	})

	t.Run("revokes prior session best-effort on repeated login without blocking redirect", func(t *testing.T) {
		svc := &stubAuthAppService{
			loginResult: appauth.FeishuLoginResp{
				SessionID: "sid_new_session",
				MaxAge:    7 * 24 * time.Hour,
			},
			revokeErr: errors.New("redis temporary failure"),
		}
		router := newTestAuthRouter(t, svc, CookieConfig{Name: "wasteland_session", Secure: true})

		req := httptest.NewRequest(http.MethodGet, LarkCallbackPath+"?code=c_relogin&state=s_relogin", nil)
		req.AddCookie(&http.Cookie{Name: DefaultOAuthStateCookieName, Value: "s_relogin"})
		req.AddCookie(&http.Cookie{Name: "wasteland_session", Value: "sid_old_session"})
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusFound || rec.Header().Get("Location") != "/" {
			t.Fatalf("GET %s = (%d, loc=%q), want (302, /)", LarkCallbackPath, rec.Code, rec.Header().Get("Location"))
		}
		if svc.revokeCalls != 1 || svc.gotRevokeID != "sid_old_session" {
			t.Fatalf("expected old session revoked once, got calls=%d id=%q", svc.revokeCalls, svc.gotRevokeID)
		}
		if !strings.Contains(strings.Join(rec.Header().Values("Set-Cookie"), "\n"), "wasteland_session=sid_new_session") {
			t.Fatalf("expected new session cookie written, got %v", rec.Header().Values("Set-Cookie"))
		}
	})

	t.Run("clears state cookie and redirects 302 to /?auth_error=<code> on failure without setting session cookie", func(t *testing.T) {
		cases := []struct {
			name     string
			query    string
			loginErr error
			wantLoc  string
		}{
			{
				name:     "cancelled",
				query:    "?error=access_denied",
				loginErr: apperr.BadRequest(apperr.CodeAuthCancelled, "飞书授权未完成", nil),
				wantLoc:  "/?auth_error=AUTH_CANCELLED",
			},
			{
				name:     "state invalid",
				query:    "?code=c1&state=bad",
				loginErr: apperr.BadRequest(apperr.CodeAuthStateInvalid, "state 无效", nil),
				wantLoc:  "/?auth_error=AUTH_STATE_INVALID",
			},
			{
				name:     "invalid code",
				query:    "?code=expired&state=s1",
				loginErr: apperr.Unauthorized(apperr.CodeAuthInvalidCode, "授权码无效", errors.New("invalid_grant")),
				wantLoc:  "/?auth_error=AUTH_INVALID_CODE",
			},
			{
				name:     "user disabled",
				query:    "?code=c1&state=s1",
				loginErr: apperr.Of(apperr.KindAuthUserDisabled, nil),
				wantLoc:  "/?auth_error=AUTH_USER_DISABLED",
			},
			{
				name:     "redirect uri mismatch",
				query:    "?code=c1&state=s1",
				loginErr: apperr.Of(apperr.KindAuthRedirectURIMismatch, nil),
				wantLoc:  "/?auth_error=AUTH_REDIRECT_URI_MISMATCH",
			},
			{
				name:     "provider unconfigured",
				query:    "?code=c1&state=s1",
				loginErr: apperr.Of(apperr.KindAuthProviderUnconfigured, nil),
				wantLoc:  "/?auth_error=AUTH_PROVIDER_UNCONFIGURED",
			},
			{
				name:     "unknown internal error falls back to INTERNAL_ERROR",
				query:    "?code=c1&state=s1",
				loginErr: errors.New("unexpected db panic"),
				wantLoc:  "/?auth_error=INTERNAL_ERROR",
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				svc := &stubAuthAppService{loginErr: tc.loginErr}
				router := newTestAuthRouter(t, svc, CookieConfig{Name: "wasteland_session"})

				req := httptest.NewRequest(http.MethodGet, LarkCallbackPath+tc.query, nil)
				req.AddCookie(&http.Cookie{Name: DefaultOAuthStateCookieName, Value: "s1"})
				rec := httptest.NewRecorder()
				router.ServeHTTP(rec, req)

				if rec.Code != http.StatusFound {
					t.Fatalf("status = %d, want 302", rec.Code)
				}
				if loc := rec.Header().Get("Location"); loc != tc.wantLoc {
					t.Fatalf("Location = %q, want %q", loc, tc.wantLoc)
				}
				joined := strings.Join(rec.Header().Values("Set-Cookie"), "\n")
				if !strings.Contains(joined, "wasteland_oauth_state=; Path=/api/auth/lark/callback; Max-Age=0") {
					t.Fatalf("expected oauth state cookie cleared, got %q", joined)
				}
				if strings.Contains(joined, "wasteland_session=") {
					t.Fatalf("must not set session cookie on callback failure, got %q", joined)
				}
			})
		}
	})
}

func TestHandlerLogout(t *testing.T) {
	t.Run("revokes session, clears cookie, and returns 200 OK when cookie is present", func(t *testing.T) {
		svc := &stubAuthAppService{}
		router := newTestAuthRouter(t, svc, CookieConfig{Name: "wasteland_session", Secure: true})

		req := httptest.NewRequest(http.MethodPost, LogoutPath, nil)
		req.AddCookie(&http.Cookie{Name: "wasteland_session", Value: "sid_logout_1"})
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("POST /api/auth/logout status = %d, want 200, body=%s", rec.Code, rec.Body.String())
		}
		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("json.Unmarshal() failed: %v", err)
		}
		if body["code"] != api.CodeOK || len(body) != 1 {
			t.Fatalf("unexpected logout response body: %+v", body)
		}
		if svc.revokeCalls != 1 || svc.gotRevokeID != "sid_logout_1" {
			t.Fatalf("unexpected revoke call: calls=%d id=%q", svc.revokeCalls, svc.gotRevokeID)
		}

		clearHeader := rec.Header().Get("Set-Cookie")
		if !strings.Contains(clearHeader, "wasteland_session=") || !strings.Contains(clearHeader, "Max-Age=0") || !strings.Contains(clearHeader, "Secure") {
			t.Fatalf("unexpected clear Set-Cookie header: %q", clearHeader)
		}
	})

	t.Run("remains idempotent and clears cookie with 200 OK even without session cookie", func(t *testing.T) {
		svc := &stubAuthAppService{}
		router := newTestAuthRouter(t, svc, CookieConfig{Name: "wasteland_session", Secure: false})

		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, LogoutPath, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("logout without cookie status = %d, want 200, body=%s", rec.Code, rec.Body.String())
		}
		if svc.revokeCalls != 1 || svc.gotRevokeID != "" {
			t.Fatalf("unexpected revoke call: calls=%d id=%q", svc.revokeCalls, svc.gotRevokeID)
		}
		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("json.Unmarshal() failed: %v", err)
		}
		if body["code"] != api.CodeOK || len(body) != 1 {
			t.Fatalf("unexpected logout response body: %+v", body)
		}
		clearHeader := rec.Header().Get("Set-Cookie")
		if !strings.Contains(clearHeader, "wasteland_session=") || !strings.Contains(clearHeader, "Max-Age=0") {
			t.Fatalf("expected clear Set-Cookie header even without cookie, got %q", clearHeader)
		}
	})

	t.Run("maps revoke failure to standard JSON error without leaking cause or clearing cookie", func(t *testing.T) {
		svc := &stubAuthAppService{
			revokeErr: apperr.Internal("退出登录失败，请稍后重试", errors.New("secret redis password error")),
		}
		router := newTestAuthRouter(t, svc, CookieConfig{Name: "wasteland_session", Secure: false})

		req := httptest.NewRequest(http.MethodPost, LogoutPath, nil)
		req.AddCookie(&http.Cookie{Name: "wasteland_session", Value: "sid_1"})
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want 500", rec.Code)
		}
		if rec.Header().Get("Set-Cookie") != "" {
			t.Fatalf("expected no Set-Cookie on revoke error, got %q", rec.Header().Get("Set-Cookie"))
		}
		if strings.Contains(rec.Body.String(), "secret redis password") {
			t.Fatalf("response leaked internal cause: %s", rec.Body.String())
		}

		var body api.ResponseErr
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("json.Unmarshal() failed: %v", err)
		}
		if body.Code != apperr.CodeInternalError || body.Message != "退出登录失败，请稍后重试" {
			t.Fatalf("unexpected error body: %+v", body)
		}
	})
}
