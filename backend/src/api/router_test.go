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

func TestNewRouterRegistersRoutesAndRecoversPanic(t *testing.T) {
	router, err := NewRouter(gin.TestMode, stubRegistrar{}, nil)
	if err != nil {
		t.Fatalf("NewRouter() unexpected error: %v", err)
	}

	router.GET("/panic", func(*gin.Context) {
		panic("boom")
	})

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Body.String() != "pong" {
		t.Fatalf("GET /ping = (%d, %q), want (200, pong)", rec.Code, rec.Body.String())
	}

	panicReq := httptest.NewRequest(http.MethodGet, "/panic", nil)
	panicRec := httptest.NewRecorder()
	router.ServeHTTP(panicRec, panicReq)
	if panicRec.Code != http.StatusInternalServerError {
		t.Fatalf("GET /panic status = %d, want 500", panicRec.Code)
	}
}

func TestNewRouterRejectsInvalidMode(t *testing.T) {
	if _, err := NewRouter("staging"); err == nil {
		t.Fatal("NewRouter(staging) expected error, got nil")
	}
}

func TestWriteError(t *testing.T) {
	router, err := NewRouter(gin.TestMode)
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
	var body1 map[string]string
	if err := json.Unmarshal(rec1.Body.Bytes(), &body1); err != nil {
		t.Fatalf("json.Unmarshal() failed: %v", err)
	}
	if body1["code"] != apperr.CodeAuthInvalidParams || body1["message"] != "参数非法" {
		t.Fatalf("unexpected /app-err body: %+v", body1)
	}

	rec2 := httptest.NewRecorder()
	router.ServeHTTP(rec2, httptest.NewRequest(http.MethodGet, "/raw-err", nil))
	if rec2.Code != http.StatusInternalServerError || strings.Contains(rec2.Body.String(), "raw sql error") {
		t.Fatalf("GET /raw-err = (%d, %s)", rec2.Code, rec2.Body.String())
	}
	var body2 map[string]string
	if err := json.Unmarshal(rec2.Body.Bytes(), &body2); err != nil {
		t.Fatalf("json.Unmarshal() failed: %v", err)
	}
	if body2["code"] != apperr.CodeInternalError {
		t.Fatalf("unexpected /raw-err body: %+v", body2)
	}
}
