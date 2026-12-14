package schedulers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/shanglihong/wasteland/backend/src/api"
	"github.com/shanglihong/wasteland/backend/src/common/apperr"
)

type dummyRegistrar struct {
	path string
}

func (d dummyRegistrar) RegisterRoutes(router gin.IRoutes) {
	router.POST(d.path, func(c *gin.Context) {
		api.WriteSuccess(c, gin.H{"ok": true})
	})
}

func TestTokenAuth_EmptyTokenAllowsRequest(t *testing.T) {
	router, err := api.NewRouter(
		gin.TestMode,
		[]gin.HandlerFunc{api.ForPathPrefix(PathPrefix, TokenAuth(""))},
		dummyRegistrar{path: "/schedulers/test/run"},
	)
	if err != nil {
		t.Fatalf("NewRouter error: %v", err)
	}

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/schedulers/test/run", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK when token empty, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestTokenAuth_VerifiesHeaderAndIsolatesOtherRoutes(t *testing.T) {
	router, err := api.NewRouter(
		gin.TestMode,
		[]gin.HandlerFunc{api.ForPathPrefix(PathPrefix, TokenAuth("secret-cron-token"))},
		dummyRegistrar{path: "/schedulers/test/run"},
		dummyRegistrar{path: "/api/public/ping"},
	)
	if err != nil {
		t.Fatalf("NewRouter error: %v", err)
	}

	// 缺少 Token -> 401
	recMissing := httptest.NewRecorder()
	router.ServeHTTP(recMissing, httptest.NewRequest(http.MethodPost, "/schedulers/test/run", nil))
	if recMissing.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", recMissing.Code)
	}
	var errBody api.ResponseErr
	if err := json.Unmarshal(recMissing.Body.Bytes(), &errBody); err != nil {
		t.Fatalf("unmarshal error response: %v", err)
	}
	if errBody.Code != apperr.CodeAuthUnauthorized {
		t.Fatalf("expected error code %s, got %s", apperr.CodeAuthUnauthorized, errBody.Code)
	}

	// 错误 Token -> 401
	reqBad := httptest.NewRequest(http.MethodPost, "/schedulers/test/run", nil)
	reqBad.Header.Set(TokenHeader, "wrong-token")
	recBad := httptest.NewRecorder()
	router.ServeHTTP(recBad, reqBad)
	if recBad.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 with bad token, got %d", recBad.Code)
	}

	// 正确 Token -> 200
	reqOK := httptest.NewRequest(http.MethodPost, "/schedulers/test/run", nil)
	reqOK.Header.Set(TokenHeader, "secret-cron-token")
	recOK := httptest.NewRecorder()
	router.ServeHTTP(recOK, reqOK)
	if recOK.Code != http.StatusOK {
		t.Fatalf("expected 200 with valid token, got %d: %s", recOK.Code, recOK.Body.String())
	}

	// 不影响 /api 路径
	recOther := httptest.NewRecorder()
	router.ServeHTTP(recOther, httptest.NewRequest(http.MethodPost, "/api/public/ping", nil))
	if recOther.Code != http.StatusOK {
		t.Fatalf("expected /api route unaffected (200), got %d", recOther.Code)
	}
}
