package middleware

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
	apiauth "github.com/shanglihong/wasteland/backend/src/api/auth"
	appauth "github.com/shanglihong/wasteland/backend/src/application/auth"
	"github.com/shanglihong/wasteland/backend/src/common/apperr"
	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
)

type stubAuthService struct {
	verifySession appauth.Session
	verifyErr     error
	verifyCalls   int
	gotVerifyID   string
}

func (s *stubAuthService) PrepareFeishuAuthorize(_ context.Context, _ appauth.FeishuAuthorizeReq) (appauth.FeishuAuthorizeResp, error) {
	return appauth.FeishuAuthorizeResp{}, nil
}

func (s *stubAuthService) LoginWithFeishu(_ context.Context, _ appauth.FeishuCallbackReq) (appauth.FeishuLoginResp, error) {
	return appauth.FeishuLoginResp{}, nil
}

func (s *stubAuthService) ExchangeFeishuCode(_ context.Context, _ appauth.FeishuCallbackReq) (appauth.OAuthIdentity, error) {
	return appauth.OAuthIdentity{}, nil
}

func (s *stubAuthService) GetCurrentUser(_ context.Context, _ appauth.CurrentUserReq) (appauth.CurrentUserResp, error) {
	return appauth.CurrentUserResp{}, nil
}

func (s *stubAuthService) IssueSession(_ context.Context, _ appauth.IssueSessionReq) (appauth.Session, error) {
	return appauth.Session{}, nil
}

func (s *stubAuthService) VerifySession(_ context.Context, req appauth.VerifySessionReq) (appauth.Session, error) {
	s.verifyCalls++
	s.gotVerifyID = req.SessionID
	return s.verifySession, s.verifyErr
}

func (s *stubAuthService) RevokeSession(_ context.Context, _ appauth.RevokeSessionReq) (appauth.RevokeSessionResp, error) {
	return appauth.RevokeSessionResp{}, nil
}

func TestSessionMiddleware(t *testing.T) {
	cookieCfg := apiauth.CookieConfig{Name: "wasteland_session", Secure: true}

	t.Run("attaches verified session to request context and invokes downstream handler", func(t *testing.T) {
		expected := appauth.Session{
			ID:          "sid_valid",
			UserID:      "usr_01",
			Provider:    commonauth.ProviderFeishu,
			DisplayName: "张三",
			AvatarURL:   "https://example.com/a.png",
			Email:       "zhangsan@example.com",
			CreatedAt:   time.Date(2026, 12, 10, 15, 0, 0, 0, time.UTC),
			MaxAge:      7 * 24 * time.Hour,
		}
		svc := &stubAuthService{verifySession: expected}
		router, _ := api.NewRouter(gin.TestMode, nil)

		var (
			gotCtxSession commonauth.SessionContext
			gotCtxOK      bool
		)
		router.GET("/protected", Session(svc, cookieCfg), func(c *gin.Context) {
			gotCtxSession, gotCtxOK = commonauth.SessionFromContext(c.Request.Context())
			c.Status(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		req.AddCookie(&http.Cookie{Name: "wasteland_session", Value: "sid_valid"})
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("GET /protected status = %d, want 200", rec.Code)
		}
		if svc.gotVerifyID != "sid_valid" {
			t.Fatalf("verifyID = %q, want %q", svc.gotVerifyID, "sid_valid")
		}
		if !gotCtxOK || gotCtxSession.SessionID != "sid_valid" || gotCtxSession.UserID != "usr_01" ||
			gotCtxSession.Provider != commonauth.ProviderFeishu || gotCtxSession.DisplayName != "张三" ||
			gotCtxSession.AvatarURL != "https://example.com/a.png" || gotCtxSession.Email != "zhangsan@example.com" {
			t.Fatalf("unexpected request context session: ok=%v session=%+v", gotCtxOK, gotCtxSession)
		}
	})

	t.Run("aborts with 401 when session is invalid or missing and clears stale cookie", func(t *testing.T) {
		svc := &stubAuthService{
			verifyErr: apperr.Unauthorized(apperr.CodeAuthUnauthorized, "未登录或会话已失效", nil),
		}
		router, _ := api.NewRouter(gin.TestMode, nil)

		nextCalled := false
		router.GET("/protected", Session(svc, cookieCfg), func(c *gin.Context) {
			nextCalled = true
			c.Status(http.StatusOK)
		})

		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/protected", nil))
		if rec.Code != http.StatusUnauthorized || nextCalled || rec.Header().Get("Set-Cookie") != "" {
			t.Fatalf("GET /protected without cookie = (%d, next=%v, cookie=%q)", rec.Code, nextCalled, rec.Header().Get("Set-Cookie"))
		}

		reqStale := httptest.NewRequest(http.MethodGet, "/protected", nil)
		reqStale.AddCookie(&http.Cookie{Name: "wasteland_session", Value: "sid_stale"})
		recStale := httptest.NewRecorder()
		router.ServeHTTP(recStale, reqStale)
		if recStale.Code != http.StatusUnauthorized || nextCalled || !strings.Contains(recStale.Header().Get("Set-Cookie"), "Max-Age=0") {
			t.Fatalf("GET /protected with stale cookie = (%d, next=%v, cookie=%q)", recStale.Code, nextCalled, recStale.Header().Get("Set-Cookie"))
		}

		var body api.ResponseErr
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("json.Unmarshal() failed: %v", err)
		}
		if body.Code != apperr.CodeAuthUnauthorized {
			t.Fatalf("unexpected error body: %+v", body)
		}
	})

	t.Run("aborts with 500 when session verification fails or middleware misconfigured", func(t *testing.T) {
		svc := &stubAuthService{
			verifyErr: errors.New("unexpected panic-like error"),
		}
		router, _ := api.NewRouter(gin.TestMode, nil)

		nextCalled := false
		router.GET("/protected", Session(svc, cookieCfg), func(c *gin.Context) {
			nextCalled = true
		})
		router.GET("/bad-cookie", Session(&stubAuthService{}, apiauth.CookieConfig{Name: ""}), func(c *gin.Context) {
			nextCalled = true
		})
		router.GET("/nil-svc", Session(nil, cookieCfg), func(c *gin.Context) {
			nextCalled = true
		})

		for _, path := range []string{"/protected", "/bad-cookie", "/nil-svc"} {
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
			if rec.Code != http.StatusInternalServerError || nextCalled {
				t.Fatalf("GET %s status = %d nextCalled=%v, want 500 false", path, rec.Code, nextCalled)
			}
		}
	})
}
