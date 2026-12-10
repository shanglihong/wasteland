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
	verifySession appauth.Session
	verifyErr     error
	verifyCalls   int
	gotVerifyID   string

	revokeErr   error
	revokeCalls int
	gotRevokeID string
}

func (s *stubAuthAppService) ExchangeFeishuCode(_ context.Context, _ appauth.FeishuCallbackInput) (appauth.OAuthIdentity, error) {
	return appauth.OAuthIdentity{}, nil
}

func (s *stubAuthAppService) IssueSession(_ context.Context, _ string, _ commonauth.Provider) (appauth.Session, error) {
	return appauth.Session{}, nil
}

func (s *stubAuthAppService) VerifySession(_ context.Context, sessionID string) (appauth.Session, error) {
	s.verifyCalls++
	s.gotVerifyID = sessionID
	return s.verifySession, s.verifyErr
}

func (s *stubAuthAppService) RevokeSession(_ context.Context, sessionID string) error {
	s.revokeCalls++
	s.gotRevokeID = sessionID
	return s.revokeErr
}

func TestNewHandlerValidation(t *testing.T) {
	if _, err := NewHandler(nil, CookieConfig{Name: "wasteland_session"}); err == nil {
		t.Fatal("NewHandler(nil) expected error, got nil")
	}
	if _, err := NewHandler(&stubAuthAppService{}, CookieConfig{Name: ""}); err == nil {
		t.Fatal("NewHandler(empty cookie name) expected error, got nil")
	}
	if _, err := NewHandler(&stubAuthAppService{}, CookieConfig{Name: "bad;name"}); err == nil {
		t.Fatal("NewHandler(invalid cookie name) expected error, got nil")
	}
}

func TestCookieHelpers(t *testing.T) {
	rec := httptest.NewRecorder()
	SetSessionCookie(rec, CookieConfig{Name: "wasteland_session", Secure: true}, "sid_opaque_123", 7*24*time.Hour)

	setHeader := rec.Header().Get("Set-Cookie")
	for _, want := range []string{
		"wasteland_session=sid_opaque_123",
		"Path=/",
		"Max-Age=604800",
		"HttpOnly",
		"Secure",
		"SameSite=Lax",
	} {
		if !strings.Contains(setHeader, want) {
			t.Fatalf("Set-Cookie = %q, missing %q", setHeader, want)
		}
	}

	clearRec := httptest.NewRecorder()
	ClearSessionCookie(clearRec, CookieConfig{Name: "wasteland_session", Secure: false})

	clearHeader := clearRec.Header().Get("Set-Cookie")
	for _, want := range []string{
		"wasteland_session=",
		"Path=/",
		"Max-Age=0",
		"HttpOnly",
		"SameSite=Lax",
	} {
		if !strings.Contains(clearHeader, want) {
			t.Fatalf("Clear Set-Cookie = %q, missing %q", clearHeader, want)
		}
	}
	if strings.Contains(clearHeader, "Secure") {
		t.Fatalf("expected non-secure clear cookie, got %q", clearHeader)
	}

	subSecondRec := httptest.NewRecorder()
	SetSessionCookie(subSecondRec, CookieConfig{Name: "wasteland_session"}, "sid_short", 500*time.Millisecond)
	if !strings.Contains(subSecondRec.Header().Get("Set-Cookie"), "Max-Age=1") {
		t.Fatalf("expected sub-second ttl to clamp to Max-Age=1, got %q", subSecondRec.Header().Get("Set-Cookie"))
	}

	nonPositiveRec := httptest.NewRecorder()
	SetSessionCookie(nonPositiveRec, CookieConfig{Name: "wasteland_session"}, "sid_zero", 0)
	if !strings.Contains(nonPositiveRec.Header().Get("Set-Cookie"), "Max-Age=0") {
		t.Fatalf("expected non-positive ttl to clear cookie with Max-Age=0, got %q", nonPositiveRec.Header().Get("Set-Cookie"))
	}

	emptyIDRec := httptest.NewRecorder()
	SetSessionCookie(emptyIDRec, CookieConfig{Name: "wasteland_session"}, "", time.Hour)
	if !strings.Contains(emptyIDRec.Header().Get("Set-Cookie"), "Max-Age=0") {
		t.Fatalf("expected empty sessionID to clear cookie with Max-Age=0, got %q", emptyIDRec.Header().Get("Set-Cookie"))
	}
}

func TestHandlerLogout(t *testing.T) {
	t.Run("revokes session, clears cookie, and returns 204", func(t *testing.T) {
		svc := &stubAuthAppService{}
		handler, err := NewHandler(svc, CookieConfig{Name: "wasteland_session", Secure: true})
		if err != nil {
			t.Fatalf("NewHandler() unexpected error: %v", err)
		}

		router, err := api.NewRouter(gin.TestMode, handler)
		if err != nil {
			t.Fatalf("NewRouter() unexpected error: %v", err)
		}

		req := httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil)
		req.AddCookie(&http.Cookie{Name: "wasteland_session", Value: "sid_logout_1"})
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusNoContent {
			t.Fatalf("POST /api/auth/logout status = %d, want 204", rec.Code)
		}
		if rec.Body.Len() != 0 {
			t.Fatalf("POST /api/auth/logout body = %q, want empty", rec.Body.String())
		}
		if svc.revokeCalls != 1 || svc.gotRevokeID != "sid_logout_1" {
			t.Fatalf("unexpected revoke call: calls=%d id=%q", svc.revokeCalls, svc.gotRevokeID)
		}

		clearHeader := rec.Header().Get("Set-Cookie")
		if !strings.Contains(clearHeader, "wasteland_session=") || !strings.Contains(clearHeader, "Max-Age=0") || !strings.Contains(clearHeader, "Secure") {
			t.Fatalf("unexpected clear Set-Cookie header: %q", clearHeader)
		}
	})

	t.Run("is idempotent without cookie", func(t *testing.T) {
		svc := &stubAuthAppService{}
		handler, _ := NewHandler(svc, CookieConfig{Name: "wasteland_session", Secure: false})
		router, _ := api.NewRouter(gin.TestMode, handler)

		req := httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusNoContent {
			t.Fatalf("POST /api/auth/logout without cookie status = %d, want 204", rec.Code)
		}
		if svc.revokeCalls != 1 || svc.gotRevokeID != "" {
			t.Fatalf("unexpected revoke call: calls=%d id=%q", svc.revokeCalls, svc.gotRevokeID)
		}
		if !strings.Contains(rec.Header().Get("Set-Cookie"), "Max-Age=0") {
			t.Fatalf("expected clear cookie header, got %q", rec.Header().Get("Set-Cookie"))
		}
	})

	t.Run("maps revoke failure to standard JSON error without leaking cause", func(t *testing.T) {
		svc := &stubAuthAppService{
			revokeErr: apperr.Internal("退出登录失败，请稍后重试", errors.New("secret redis password error")),
		}
		handler, _ := NewHandler(svc, CookieConfig{Name: "wasteland_session", Secure: false})
		router, _ := api.NewRouter(gin.TestMode, handler)

		req := httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil)
		req.AddCookie(&http.Cookie{Name: "wasteland_session", Value: "sid_1"})
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want 500", rec.Code)
		}
		if strings.Contains(rec.Body.String(), "secret redis password") {
			t.Fatalf("response leaked internal cause: %s", rec.Body.String())
		}

		var body map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("json.Unmarshal() failed: %v", err)
		}
		if body["code"] != apperr.CodeInternalError || body["message"] != "退出登录失败，请稍后重试" {
			t.Fatalf("unexpected error body: %+v", body)
		}
	})
}

func TestSessionAuthMiddleware(t *testing.T) {
	t.Run("attaches verified session to context and invokes downstream handler", func(t *testing.T) {
		expected := appauth.Session{
			ID:        "sid_valid",
			UserID:    "usr_01",
			Provider:  commonauth.ProviderFeishu,
			CreatedAt: time.Date(2026, 12, 10, 15, 0, 0, 0, time.UTC),
			MaxAge:    7 * 24 * time.Hour,
		}
		svc := &stubAuthAppService{verifySession: expected}
		router, _ := api.NewRouter(gin.TestMode)

		var gotSession appauth.Session
		var gotOK bool
		router.GET("/protected", SessionAuthMiddleware(svc, "wasteland_session"), func(c *gin.Context) {
			gotSession, gotOK = SessionFromContext(c)
			c.Status(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		req.AddCookie(&http.Cookie{Name: "wasteland_session", Value: "sid_valid"})
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("GET /protected status = %d, want 200", rec.Code)
		}
		if !gotOK || gotSession != expected || svc.gotVerifyID != "sid_valid" {
			t.Fatalf("unexpected middleware session: ok=%v session=%+v verifyID=%q", gotOK, gotSession, svc.gotVerifyID)
		}
	})

	t.Run("aborts with 401 when session is invalid or missing", func(t *testing.T) {
		svc := &stubAuthAppService{
			verifyErr: apperr.Unauthorized(apperr.CodeAuthUnauthorized, "未登录或会话已失效", nil),
		}
		router, _ := api.NewRouter(gin.TestMode)

		nextCalled := false
		router.GET("/protected", SessionAuthMiddleware(svc, "wasteland_session"), func(c *gin.Context) {
			nextCalled = true
			c.Status(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized || nextCalled {
			t.Fatalf("GET /protected status = %d nextCalled=%v, want 401 false", rec.Code, nextCalled)
		}

		var body map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("json.Unmarshal() failed: %v", err)
		}
		if body["code"] != apperr.CodeAuthUnauthorized {
			t.Fatalf("unexpected error body: %+v", body)
		}
	})

	t.Run("aborts with 500 when session verification fails unexpectedly", func(t *testing.T) {
		svc := &stubAuthAppService{
			verifyErr: errors.New("unexpected panic-like error"),
		}
		router, _ := api.NewRouter(gin.TestMode)

		nextCalled := false
		router.GET("/protected", SessionAuthMiddleware(svc, "wasteland_session"), func(c *gin.Context) {
			nextCalled = true
		})

		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError || nextCalled {
			t.Fatalf("status = %d nextCalled=%v, want 500 false", rec.Code, nextCalled)
		}
	})

	t.Run("aborts with 500 when middleware misconfigured with nil service or invalid cookieName", func(t *testing.T) {
		router, _ := api.NewRouter(gin.TestMode)
		nextCalled := false
		router.GET("/bad-cookie", SessionAuthMiddleware(&stubAuthAppService{}, ""), func(c *gin.Context) {
			nextCalled = true
		})
		router.GET("/nil-svc", SessionAuthMiddleware(nil, "wasteland_session"), func(c *gin.Context) {
			nextCalled = true
		})

		rec1 := httptest.NewRecorder()
		router.ServeHTTP(rec1, httptest.NewRequest(http.MethodGet, "/bad-cookie", nil))
		if rec1.Code != http.StatusInternalServerError || nextCalled {
			t.Fatalf("/bad-cookie status = %d nextCalled=%v, want 500 false", rec1.Code, nextCalled)
		}

		rec2 := httptest.NewRecorder()
		router.ServeHTTP(rec2, httptest.NewRequest(http.MethodGet, "/nil-svc", nil))
		if rec2.Code != http.StatusInternalServerError || nextCalled {
			t.Fatalf("/nil-svc status = %d nextCalled=%v, want 500 false", rec2.Code, nextCalled)
		}
	})
}
