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

	t.Run("skips authentication for allowlisted public routes while protecting all others", func(t *testing.T) {
		svc := &stubAuthService{
			verifyErr: apperr.Unauthorized(apperr.CodeAuthUnauthorized, "未登录或会话已失效", nil),
		}
		router, _ := api.NewRouter(
			gin.TestMode,
			[]gin.HandlerFunc{
				Session(svc, cookieCfg,
					PublicRoute{Method: http.MethodGet, Path: "/health/live"},
					PublicRoute{Method: http.MethodPost, Path: "/api/auth/logout"},
				),
			},
		)
		router.GET("/health/live", func(c *gin.Context) { c.String(http.StatusOK, "alive") })
		router.POST("/api/auth/logout", func(c *gin.Context) { c.String(http.StatusOK, "logged-out") })
		router.GET("/api/auth/logout", func(c *gin.Context) { c.String(http.StatusOK, "wrong-method") })
		router.GET("/api/auth/me", func(c *gin.Context) { c.String(http.StatusOK, "me") })

		// 白名单路径免鉴权直接放行
		recLive := httptest.NewRecorder()
		router.ServeHTTP(recLive, httptest.NewRequest(http.MethodGet, "/health/live", nil))
		if recLive.Code != http.StatusOK || recLive.Body.String() != "alive" {
			t.Fatalf("GET /health/live = (%d, %q), want (200, alive)", recLive.Code, recLive.Body.String())
		}

		recLogout := httptest.NewRecorder()
		router.ServeHTTP(recLogout, httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil))
		if recLogout.Code != http.StatusOK || recLogout.Body.String() != "logged-out" {
			t.Fatalf("POST /api/auth/logout = (%d, %q), want (200, logged-out)", recLogout.Code, recLogout.Body.String())
		}
		if svc.verifyCalls != 0 {
			t.Fatalf("public routes must not call VerifySession, got %d calls", svc.verifyCalls)
		}

		// 同路径不同 HTTP Method 不在白名单中，必须拦截
		recWrongMethod := httptest.NewRecorder()
		router.ServeHTTP(recWrongMethod, httptest.NewRequest(http.MethodGet, "/api/auth/logout", nil))
		if recWrongMethod.Code != http.StatusUnauthorized {
			t.Fatalf("GET /api/auth/logout status = %d, want 401", recWrongMethod.Code)
		}

		// 非白名单路由默认全部需要鉴权
		recMe := httptest.NewRecorder()
		router.ServeHTTP(recMe, httptest.NewRequest(http.MethodGet, "/api/auth/me", nil))
		if recMe.Code != http.StatusUnauthorized {
			t.Fatalf("GET /api/auth/me status = %d, want 401", recMe.Code)
		}
		if svc.verifyCalls != 2 {
			t.Fatalf("expected 2 VerifySession calls for non-public routes, got %d", svc.verifyCalls)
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
