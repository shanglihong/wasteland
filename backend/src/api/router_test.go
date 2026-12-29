package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/shanglihong/wasteland/backend/src/common/apperr"
)

type stubRegistrar struct{}

func (stubRegistrar) RegisterRoutes(router gin.IRoutes) {
	router.GET("/ping", func(c *gin.Context) {
		c.String(http.StatusOK, "pong")
	})
}

func TestNewRouterRegistersRoutesAndMiddlewares(t *testing.T) {
	mwCalled := false
	mw := func(c *gin.Context) {
		mwCalled = true
		c.Next()
	}

	router, err := NewRouter(gin.TestMode, []gin.HandlerFunc{mw, nil}, stubRegistrar{}, nil)
	if err != nil {
		t.Fatalf("NewRouter() unexpected error: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Body.String() != "pong" || !mwCalled {
		t.Fatalf("GET /ping = (%d, %q, mwCalled=%v), want (200, pong, true)", rec.Code, rec.Body.String(), mwCalled)
	}
}

func TestNewRouterRejectsInvalidMode(t *testing.T) {
	if _, err := NewRouter("staging", nil); err == nil {
		t.Fatal("NewRouter(staging) expected error, got nil")
	}
}

func TestNewRouterWithTrustedProxiesResolvesClientIP(t *testing.T) {
	router, err := NewRouterWithTrustedProxies(gin.TestMode, []string{"127.0.0.1"}, nil)
	if err != nil {
		t.Fatalf("NewRouterWithTrustedProxies() unexpected error: %v", err)
	}
	router.GET("/ip", func(c *gin.Context) {
		c.String(http.StatusOK, c.ClientIP())
	})

	req := httptest.NewRequest(http.MethodGet, "/ip", nil)
	req.RemoteAddr = "127.0.0.1:54321"
	req.Header.Set("X-Real-IP", "203.0.113.42")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Body.String() != "203.0.113.42" {
		t.Fatalf("GET /ip = (%d, %q), want (200, 203.0.113.42)", rec.Code, rec.Body.String())
	}
}

type pathRegistrar struct {
	path  string
	calls *int
}

func (p pathRegistrar) RegisterRoutes(router gin.IRoutes) {
	router.GET(p.path, func(c *gin.Context) {
		if p.calls != nil {
			*p.calls++
		}
		c.String(http.StatusOK, p.path)
	})
}

func TestForPathPrefixIsolatesMiddlewaresByRoutePrefix(t *testing.T) {
	var (
		apiMWCalls   int
		schedMWCalls int
		healthCalls  int
		apiCalls     int
		schedCalls   int
		apiaryCalls  int
	)

	router, err := NewRouter(
		gin.TestMode,
		[]gin.HandlerFunc{
			ForPathPrefix("/api", func(c *gin.Context) {
				apiMWCalls++
				c.Next()
			}),
			ForPathPrefix("/schedulers", func(c *gin.Context) {
				schedMWCalls++
				if c.GetHeader("X-Token") != "ok" {
					c.AbortWithStatus(http.StatusUnauthorized)
					return
				}
				c.Next()
			}),
		},
		pathRegistrar{path: "/health/live", calls: &healthCalls},
		pathRegistrar{path: "/api/items", calls: &apiCalls},
		pathRegistrar{path: "/apiary", calls: &apiaryCalls},
		pathRegistrar{path: "/schedulers/sync", calls: &schedCalls},
	)
	if err != nil {
		t.Fatalf("NewRouter() unexpected error: %v", err)
	}

	// /health/live 不触发任何业务或调度中间件
	recHealth := httptest.NewRecorder()
	router.ServeHTTP(recHealth, httptest.NewRequest(http.MethodGet, "/health/live", nil))
	if recHealth.Code != http.StatusOK || healthCalls != 1 || apiMWCalls != 0 || schedMWCalls != 0 {
		t.Fatalf("health route mismatch: status=%d calls=%d apiMW=%d schedMW=%d", recHealth.Code, healthCalls, apiMWCalls, schedMWCalls)
	}

	// /apiary 不应被 "/api" 前缀误匹配
	recApiary := httptest.NewRecorder()
	router.ServeHTTP(recApiary, httptest.NewRequest(http.MethodGet, "/apiary", nil))
	if recApiary.Code != http.StatusOK || apiaryCalls != 1 || apiMWCalls != 0 || schedMWCalls != 0 {
		t.Fatalf("apiary route falsely matched /api: status=%d calls=%d apiMW=%d schedMW=%d", recApiary.Code, apiaryCalls, apiMWCalls, schedMWCalls)
	}

	// /api/items 仅触发 apiMW，且下游处理器仅执行一次
	recAPI := httptest.NewRecorder()
	router.ServeHTTP(recAPI, httptest.NewRequest(http.MethodGet, "/api/items", nil))
	if recAPI.Code != http.StatusOK || apiCalls != 1 || apiMWCalls != 1 || schedMWCalls != 0 {
		t.Fatalf("api route mismatch: status=%d calls=%d apiMW=%d schedMW=%d", recAPI.Code, apiCalls, apiMWCalls, schedMWCalls)
	}

	// /schedulers/sync 鉴权失败直接中断，不触发 apiMW 且不进入下游
	recSchedDeny := httptest.NewRecorder()
	router.ServeHTTP(recSchedDeny, httptest.NewRequest(http.MethodGet, "/schedulers/sync", nil))
	if recSchedDeny.Code != http.StatusUnauthorized || schedCalls != 0 || apiMWCalls != 1 || schedMWCalls != 1 {
		t.Fatalf("scheduler deny mismatch: status=%d calls=%d apiMW=%d schedMW=%d", recSchedDeny.Code, schedCalls, apiMWCalls, schedMWCalls)
	}

	// /schedulers/sync 鉴权通过仅触发 schedMW，且下游仅执行一次
	reqSchedOK := httptest.NewRequest(http.MethodGet, "/schedulers/sync", nil)
	reqSchedOK.Header.Set("X-Token", "ok")
	recSchedOK := httptest.NewRecorder()
	router.ServeHTTP(recSchedOK, reqSchedOK)
	if recSchedOK.Code != http.StatusOK || schedCalls != 1 || apiMWCalls != 1 || schedMWCalls != 2 {
		t.Fatalf("scheduler allow mismatch: status=%d calls=%d apiMW=%d schedMW=%d", recSchedOK.Code, schedCalls, apiMWCalls, schedMWCalls)
	}
}

func TestWriteError(t *testing.T) {
	router, err := NewRouter(gin.TestMode, nil)
	if err != nil {
		t.Fatalf("NewRouter() unexpected error: %v", err)
	}

	router.GET("/app-err", func(c *gin.Context) {
		WriteError(c, apperr.BadRequest(apperr.CodeAuthInvalidParams, "参数非法", errors.New("internal detail")))
	})
	router.GET("/raw-err", func(c *gin.Context) {
		WriteError(c, errors.New("raw sql error"))
	})

	rec1 := httptest.NewRecorder()
	router.ServeHTTP(rec1, httptest.NewRequest(http.MethodGet, "/app-err", nil))
	if rec1.Code != http.StatusBadRequest || strings.Contains(rec1.Body.String(), "internal detail") {
		t.Fatalf("GET /app-err = (%d, %s)", rec1.Code, rec1.Body.String())
	}
	var body1 ResponseErr
	if err := json.Unmarshal(rec1.Body.Bytes(), &body1); err != nil {
		t.Fatalf("json.Unmarshal() failed: %v", err)
	}
	if body1.Code != apperr.CodeAuthInvalidParams || body1.Message != "参数非法" {
		t.Fatalf("unexpected /app-err body: %+v", body1)
	}

	rec2 := httptest.NewRecorder()
	router.ServeHTTP(rec2, httptest.NewRequest(http.MethodGet, "/raw-err", nil))
	if rec2.Code != http.StatusInternalServerError || strings.Contains(rec2.Body.String(), "raw sql error") {
		t.Fatalf("GET /raw-err = (%d, %s)", rec2.Code, rec2.Body.String())
	}
	var body2 ResponseErr
	if err := json.Unmarshal(rec2.Body.Bytes(), &body2); err != nil {
		t.Fatalf("json.Unmarshal() failed: %v", err)
	}
	if body2.Code != apperr.CodeInternalError || body2.Message == "" {
		t.Fatalf("unexpected /raw-err body: %+v", body2)
	}
}
