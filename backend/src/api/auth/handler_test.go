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
	loginResult appauth.FeishuLoginResp
	loginErr    error
	loginCalls  int
	gotLoginIn  appauth.FeishuCallbackReq

	revokeErr   error
	revokeCalls int
	gotRevokeID string
}

func (s *stubAuthAppService) LoginWithFeishu(_ context.Context, req appauth.FeishuCallbackReq) (appauth.FeishuLoginResp, error) {
	s.loginCalls++
	s.gotLoginIn = req
	return s.loginResult, s.loginErr
}

func (s *stubAuthAppService) ExchangeFeishuCode(_ context.Context, _ appauth.FeishuCallbackReq) (appauth.OAuthIdentity, error) {
	return appauth.OAuthIdentity{}, nil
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

func TestHandlerLarkCallback(t *testing.T) {
	t.Run("sets session cookie and returns user payload on success", func(t *testing.T) {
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

		reqBody := `{"code":"feishu_code_1","state":"csrf_state_1","redirectUri":"http://localhost:5173/auth/lark/callback"}`
		req := httptest.NewRequest(http.MethodPost, LarkCallbackPath, strings.NewReader(reqBody))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("POST /api/auth/lark/callback status = %d, want 200, body=%s", rec.Code, rec.Body.String())
		}
		if strings.Contains(rec.Body.String(), "sid_feishu_ok") {
			t.Fatalf("response body must not leak SessionID: %s", rec.Body.String())
		}
		if svc.loginCalls != 1 || svc.gotLoginIn.Code != "feishu_code_1" ||
			svc.gotLoginIn.State != "csrf_state_1" || svc.gotLoginIn.RedirectURI != "http://localhost:5173/auth/lark/callback" {
			t.Fatalf("unexpected login call: calls=%d input=%+v", svc.loginCalls, svc.gotLoginIn)
		}

		setCookie := rec.Header().Get("Set-Cookie")
		for _, want := range []string{"wasteland_session=sid_feishu_ok", "Path=/", "Max-Age=604800", "HttpOnly", "Secure", "SameSite=Lax"} {
			if !strings.Contains(setCookie, want) {
				t.Fatalf("Set-Cookie = %q, missing %q", setCookie, want)
			}
		}

		var decoded struct {
			Code string `json:"code"`
			Data struct {
				User map[string]any `json:"user"`
			} `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &decoded); err != nil {
			t.Fatalf("json.Unmarshal() failed: %v", err)
		}
		if decoded.Code != api.CodeOK {
			t.Fatalf("response code = %q, want %q", decoded.Code, api.CodeOK)
		}
		if decoded.Data.User["id"] != "123456789012345" || decoded.Data.User["name"] != "张三" ||
			decoded.Data.User["provider"] != "feishu" || decoded.Data.User["avatarUrl"] != "https://s1-imfile.feishucdn.com/avatar.png" ||
			decoded.Data.User["email"] != "zhangsan@example.com" || len(decoded.Data.User) != 5 {
			t.Fatalf("unexpected response user payload: %+v", decoded.Data.User)
		}
	})

	t.Run("rejects malformed JSON body with 400 AUTH_INVALID_PARAMS", func(t *testing.T) {
		svc := &stubAuthAppService{}
		router := newTestAuthRouter(t, svc, CookieConfig{Name: "wasteland_session"})

		for _, raw := range []string{"", "{broken", `{"code":"a"}{"extra":1}`} {
			req := httptest.NewRequest(http.MethodPost, LarkCallbackPath, strings.NewReader(raw))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("body=%q status = %d, want 400", raw, rec.Code)
			}
			var body api.ResponseErr
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("json.Unmarshal() failed: %v", err)
			}
			if body.Code != apperr.CodeAuthInvalidParams {
				t.Fatalf("body=%q code = %q, want %q", raw, body.Code, apperr.CodeAuthInvalidParams)
			}
		}
		if svc.loginCalls != 0 {
			t.Fatalf("service must not be called on malformed JSON, got %d calls", svc.loginCalls)
		}
	})

	t.Run("maps application errors without setting cookie", func(t *testing.T) {
		svc := &stubAuthAppService{
			loginErr: apperr.Unauthorized(apperr.CodeAuthInvalidCode, "授权码无效或已过期，请重新扫码登录", errors.New("invalid_grant")),
		}
		router := newTestAuthRouter(t, svc, CookieConfig{Name: "wasteland_session"})

		req := httptest.NewRequest(http.MethodPost, LarkCallbackPath, strings.NewReader(`{"code":"bad","state":"s","redirectUri":"http://localhost:5173/auth/lark/callback"}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", rec.Code)
		}
		if rec.Header().Get("Set-Cookie") != "" {
			t.Fatalf("expected no Set-Cookie on error, got %q", rec.Header().Get("Set-Cookie"))
		}
		var body api.ResponseErr
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("json.Unmarshal() failed: %v", err)
		}
		if body.Code != apperr.CodeAuthInvalidCode {
			t.Fatalf("unexpected error body: %+v", body)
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
