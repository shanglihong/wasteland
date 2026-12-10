package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"syscall"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/shanglihong/wasteland/backend/src/api"
	"github.com/shanglihong/wasteland/backend/src/common/apperr"
)

func TestRecoveryConvertsAppPanicToStandardErrorResp(t *testing.T) {
	var logBuf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelWarn}))

	router, err := api.NewRouter(gin.TestMode, []gin.HandlerFunc{Recovery(logger)})
	if err != nil {
		t.Fatalf("NewRouter() unexpected error: %v", err)
	}

	router.POST("/boom", api.Handle(func(_ context.Context, _ struct{}) (struct{}, error) {
		panic("secret internal panic detail")
	}))

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/boom", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("POST /boom status = %d, want 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "secret internal panic detail") {
		t.Fatalf("response leaked panic detail: %s", rec.Body.String())
	}

	var body api.ResponseErr
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("json.Unmarshal() failed: %v, body=%q", err, rec.Body.String())
	}
	if body.Code != apperr.CodeInternalError || body.Message == "" {
		t.Fatalf("unexpected error resp body: %+v", body)
	}

	logs := logBuf.String()
	if !strings.Contains(logs, "level=ERROR") || !strings.Contains(logs, "secret internal panic detail") || !strings.Contains(logs, "stack=") {
		t.Fatalf("expected structured error log with panic and stack, got %q", logs)
	}
}

func TestRecoveryBrokenPipeAndAbortHandler(t *testing.T) {
	var logBuf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelWarn}))

	router, err := api.NewRouter(gin.TestMode, []gin.HandlerFunc{Recovery(logger)})
	if err != nil {
		t.Fatalf("NewRouter() unexpected error: %v", err)
	}

	router.GET("/broken-pipe", func(*gin.Context) {
		panic(&net.OpError{
			Op:  "write",
			Net: "tcp",
			Err: &os.SyscallError{Syscall: "write", Err: syscall.EPIPE},
		})
	})

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/broken-pipe", nil))
	if rec.Body.Len() != 0 {
		t.Fatalf("broken pipe should not write error body, got %q", rec.Body.String())
	}
	if !strings.Contains(logBuf.String(), "level=WARN") {
		t.Fatalf("expected WARN log for broken pipe, got %q", logBuf.String())
	}

	router.GET("/abort", func(*gin.Context) {
		panic(http.ErrAbortHandler)
	})

	defer func() {
		r := recover()
		if r != http.ErrAbortHandler {
			t.Fatalf("expected http.ErrAbortHandler to re-panic, got %v", r)
		}
	}()
	router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/abort", nil))
}
