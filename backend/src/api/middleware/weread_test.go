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
