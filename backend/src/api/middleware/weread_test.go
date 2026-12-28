package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/shanglihong/wasteland/backend/src/api"
	"github.com/shanglihong/wasteland/backend/src/common/apperr"
)

type stubWeReadBindingChecker struct {
	err   error
	calls int
}

func (s *stubWeReadBindingChecker) EnsureWeReadBound(_ context.Context) error {
	s.calls++
	return s.err
}

func TestRequireWeReadBindingMiddleware(t *testing.T) {
	t.Run("passes through when user has bound weread credential", func(t *testing.T) {
		checker := &stubWeReadBindingChecker{}
		router, _ := api.NewRouter(gin.TestMode, nil)

		nextCalled := false
		router.GET("/api/reading/shelf/books", RequireWeReadBinding(checker), func(c *gin.Context) {
			nextCalled = true
			c.Status(http.StatusOK)
		})

		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/reading/shelf/books", nil))
		if rec.Code != http.StatusOK || !nextCalled || checker.calls != 1 {
			t.Fatalf("status=%d nextCalled=%v calls=%d, want 200/true/1", rec.Code, nextCalled, checker.calls)
		}
	})

	t.Run("aborts with 400 READING_WEREAD_UNBOUND when user has not bound weread", func(t *testing.T) {
		checker := &stubWeReadBindingChecker{
			err: apperr.Of(apperr.KindReadingWeReadUnbound, nil),
		}
		router, _ := api.NewRouter(gin.TestMode, nil)

		nextCalled := false
		router.GET("/api/reading/shelf/books", RequireWeReadBinding(checker), func(c *gin.Context) {
			nextCalled = true
			c.Status(http.StatusOK)
		})

		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/reading/shelf/books", nil))
		if rec.Code != http.StatusBadRequest || nextCalled {
			t.Fatalf("status=%d nextCalled=%v, want 400/false", rec.Code, nextCalled)
		}

		var body api.ResponseErr
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode response body: %v", err)
		}
		if body.Code != apperr.CodeReadingWeReadUnbound || body.Message == "" {
			t.Fatalf("unexpected error body: %+v", body)
		}
	})

	t.Run("aborts with 401 when session or user is unauthorized", func(t *testing.T) {
		checker := &stubWeReadBindingChecker{
			err: apperr.Of(apperr.KindAuthUnauthorized, nil),
		}
		router, _ := api.NewRouter(gin.TestMode, nil)

		nextCalled := false
		router.GET("/api/reading/shelf/books", RequireWeReadBinding(checker), func(c *gin.Context) {
			nextCalled = true
			c.Status(http.StatusOK)
		})

		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/reading/shelf/books", nil))
		if rec.Code != http.StatusUnauthorized || nextCalled {
			t.Fatalf("status=%d nextCalled=%v, want 401/false", rec.Code, nextCalled)
		}
	})

	t.Run("aborts with 500 when checker is nil", func(t *testing.T) {
		router, _ := api.NewRouter(gin.TestMode, nil)

		nextCalled := false
		router.GET("/api/reading/shelf/books", RequireWeReadBinding(nil), func(c *gin.Context) {
			nextCalled = true
			c.Status(http.StatusOK)
		})

		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/reading/shelf/books", nil))
		if rec.Code != http.StatusInternalServerError || nextCalled {
			t.Fatalf("status=%d nextCalled=%v, want 500/false", rec.Code, nextCalled)
		}
	})
}

func TestRequireWeReadBinding_PrefixWithSkipRoutes(t *testing.T) {
	checker := &stubWeReadBindingChecker{
		err: apperr.Of(apperr.KindReadingWeReadUnbound, nil),
	}
	router, _ := api.NewRouter(
		gin.TestMode,
		[]gin.HandlerFunc{
			api.ForPathPrefix("/api/reading", RequireWeReadBinding(
				checker,
				PublicRoute{Method: http.MethodGet, Path: "/api/reading/ranks"},
			)),
		},
	)

	router.GET("/api/reading/ranks", func(c *gin.Context) { c.Status(http.StatusOK) })
	router.GET("/api/reading/progress", func(c *gin.Context) { c.Status(http.StatusOK) })
	router.GET("/api/users/me", func(c *gin.Context) { c.Status(http.StatusOK) })

	// 1. /api/reading/ranks 命中白名单放行
	recRank := httptest.NewRecorder()
	router.ServeHTTP(recRank, httptest.NewRequest(http.MethodGet, "/api/reading/ranks", nil))
	if recRank.Code != http.StatusOK || checker.calls != 0 {
		t.Fatalf("GET /api/reading/ranks = (%d, calls=%d), want 200/0", recRank.Code, checker.calls)
	}

	// 2. /api/users/me 不在 /api/reading 前缀下，直接放行
	recUser := httptest.NewRecorder()
	router.ServeHTTP(recUser, httptest.NewRequest(http.MethodGet, "/api/users/me", nil))
	if recUser.Code != http.StatusOK || checker.calls != 0 {
		t.Fatalf("GET /api/users/me = (%d, calls=%d), want 200/0", recUser.Code, checker.calls)
	}

	// 3. /api/reading/progress 受前缀中间件保护，未绑定被拦截
	recProg := httptest.NewRecorder()
	router.ServeHTTP(recProg, httptest.NewRequest(http.MethodGet, "/api/reading/progress", nil))
	if recProg.Code != http.StatusBadRequest || checker.calls != 1 {
		t.Fatalf("GET /api/reading/progress = (%d, calls=%d), want 400/1", recProg.Code, checker.calls)
	}
}
