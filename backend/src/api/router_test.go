package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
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
