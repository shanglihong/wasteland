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
	logger := slog.New(slog.NewJSONHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelInfo}))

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
		`"level":"INFO"`,
		`"msg":"inbound http request"`,
		`"direction":"inbound"`,
		`"method":"GET"`,
		`"path":"/api/auth/lark/callback"`,
		`"status":302`,
		`"duration_ms":`,
		`"client_ip":"203.0.113.10"`,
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

	// 验证 4xx -> WARN（含脱敏请求体与异常响应体），5xx -> ERROR
	router.POST("/bad", func(c *gin.Context) {
		var payload map[string]any
		_ = c.ShouldBindJSON(&payload)
		c.JSON(http.StatusBadRequest, gin.H{"code": "INVALID_PARAMS", "message": "参数错误"})
	})
	router.GET("/err", func(c *gin.Context) {
		c.JSON(http.StatusInternalServerError, gin.H{"code": "INTERNAL_ERROR", "message": "服务异常"})
	})

	logBuf.Reset()
	badReq := httptest.NewRequest(http.MethodPost, "/bad", strings.NewReader(`{"bookId":"bk_1","api_key":"plain_secret","apiKey":"wrk-camel-secret"}`))
	badReq.Header.Set("Content-Type", "application/json")
	badReq.Header.Set("Authorization", "Bearer top_secret_token")
	router.ServeHTTP(httptest.NewRecorder(), badReq)
	badLog := logBuf.String()
	for _, want := range []string{
		`"level":"WARN"`,
		`"msg":"inbound http abnormal response"`,
		`"direction":"inbound"`,
		`"bookId":"bk_1"`,
		`"INVALID_PARAMS"`,
	} {
		if !strings.Contains(badLog, want) {
			t.Errorf("4xx access log missing %q, got: %s", want, badLog)
		}
	}
	for _, forbidden := range []string{"plain_secret", "wrk-camel-secret", "top_secret_token", `"headers"`} {
		if strings.Contains(badLog, forbidden) {
			t.Errorf("4xx access log must not contain %q: %s", forbidden, badLog)
		}
	}

	logBuf.Reset()
	router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/err", nil))
	if !strings.Contains(logBuf.String(), `"level":"ERROR"`) || !strings.Contains(logBuf.String(), `"INTERNAL_ERROR"`) {
		t.Errorf("5xx access log expected ERROR with response body, got: %s", logBuf.String())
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
