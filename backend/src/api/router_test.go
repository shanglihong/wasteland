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

type protectedStubRegistrar struct{}

func (protectedStubRegistrar) RegisterRoutes(router gin.IRoutes) {
	router.GET("/secret", func(c *gin.Context) {
		c.String(http.StatusOK, "top-secret")
	})
}

func TestRegisterProtectedRoutesIsolatesMiddleware(t *testing.T) {
	router, err := NewRouter(gin.TestMode, nil, stubRegistrar{})
	if err != nil {
		t.Fatalf("NewRouter() unexpected error: %v", err)
	}

	authMW := func(c *gin.Context) {
		if c.GetHeader("X-Allow") != "1" {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		c.Next()
	}
	RegisterProtectedRoutes(router, authMW, protectedStubRegistrar{})

	// 公开路由不受鉴权中间件影响
	pubRec := httptest.NewRecorder()
	router.ServeHTTP(pubRec, httptest.NewRequest(http.MethodGet, "/ping", nil))
	if pubRec.Code != http.StatusOK {
		t.Fatalf("GET /ping status = %d, want 200", pubRec.Code)
	}

	// 受保护路由未鉴权被拦截
	denyRec := httptest.NewRecorder()
	router.ServeHTTP(denyRec, httptest.NewRequest(http.MethodGet, "/secret", nil))
	if denyRec.Code != http.StatusUnauthorized {
		t.Fatalf("GET /secret without auth status = %d, want 401", denyRec.Code)
	}

	// 受保护路由鉴权通过正常返回
	allowReq := httptest.NewRequest(http.MethodGet, "/secret", nil)
	allowReq.Header.Set("X-Allow", "1")
	allowRec := httptest.NewRecorder()
	router.ServeHTTP(allowRec, allowReq)
	if allowRec.Code != http.StatusOK || allowRec.Body.String() != "top-secret" {
		t.Fatalf("GET /secret with auth = (%d, %q)", allowRec.Code, allowRec.Body.String())
	}
}
