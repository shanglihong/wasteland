package middleware

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/shanglihong/wasteland/backend/src/api"
)

func TestAccessLogRecordsStructuredFieldsAndOmitsQuery(t *testing.T) {
	t.Parallel()

	var logBuf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelInfo}))

	router, err := api.NewRouter(gin.TestMode, []gin.HandlerFunc{AccessLog(logger)})
	if err != nil {
		t.Fatalf("NewRouter() unexpected error: %v", err)
	}
	router.GET("/api/auth/lark/callback", func(c *gin.Context) {
		c.Status(http.StatusFound)
	})

	req := httptest.NewRequest(http.MethodGet, "/api/auth/lark/callback?code=secret_oauth_code&state=secret_csrf_state", nil)
	req.RemoteAddr = "203.0.113.10:54321"
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusFound {
		t.Fatalf("status = %d, want 302", rec.Code)
	}

	logOutput := logBuf.String()
	for _, want := range []string{
		"method=GET",
		"path=/api/auth/lark/callback",
		"status=302",
		"latency=",
		"client_ip=203.0.113.10",
	} {
		if !strings.Contains(logOutput, want) {
			t.Errorf("access log missing %q, got: %s", want, logOutput)
		}
	}
	for _, forbidden := range []string{"secret_oauth_code", "secret_csrf_state", "code=", "state="} {
		if strings.Contains(logOutput, forbidden) {
			t.Errorf("access log must not contain query parameter %q, got: %s", forbidden, logOutput)
		}
	}
}

func TestAccessLogWithNilLogger(t *testing.T) {
	t.Parallel()

	router, err := api.NewRouter(gin.TestMode, []gin.HandlerFunc{AccessLog(nil)})
	if err != nil {
		t.Fatalf("NewRouter() unexpected error: %v", err)
	}
	router.GET("/ping", func(c *gin.Context) {
		c.String(http.StatusOK, "pong")
	})

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/ping?token=hidden", nil))
	if rec.Code != http.StatusOK || rec.Body.String() != "pong" {
		t.Fatalf("GET /ping = (%d, %q), want (200, pong)", rec.Code, rec.Body.String())
	}
}
