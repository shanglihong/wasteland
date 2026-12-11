package user

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/shanglihong/wasteland/backend/src/api"
	appuser "github.com/shanglihong/wasteland/backend/src/application/user"
	"github.com/shanglihong/wasteland/backend/src/common/apperr"
	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
)

type stubUserAppService struct {
	meResult appuser.CurrentUserResp
	meErr    error
	meCalls  int
}

func (s *stubUserAppService) GetCurrentUser(_ context.Context, _ appuser.CurrentUserReq) (appuser.CurrentUserResp, error) {
	s.meCalls++
	return s.meResult, s.meErr
}

func TestNewHandlerValidation(t *testing.T) {
	if _, err := NewHandler(nil); err == nil {
		t.Fatal("NewHandler(nil) expected error, got nil")
	}
}

func TestHandlerMe(t *testing.T) {
	t.Run("returns 200 OK with current user profile", func(t *testing.T) {
		svc := &stubUserAppService{
			meResult: appuser.CurrentUserResp{
				User: appuser.CurrentUserView{
					ID:        "1234567890",
					Name:      "张三",
					Provider:  commonauth.ProviderFeishu,
					AvatarURL: "https://example.com/a.png",
					Email:     "zhangsan@example.com",
				},
			},
		}
		handler, err := NewHandler(svc)
		if err != nil {
			t.Fatalf("NewHandler() unexpected error: %v", err)
		}
		router, err := api.NewRouter(gin.TestMode, nil, handler)
		if err != nil {
			t.Fatalf("NewRouter() unexpected error: %v", err)
		}

		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, MePath, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d, want 200, body=%s", MePath, rec.Code, rec.Body.String())
		}

		var decoded struct {
			Code string `json:"code"`
			Data struct {
				User map[string]any `json:"user"`
			} `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &decoded); err != nil {
			t.Fatalf("json.Unmarshal() failed: %v", err)
		}
		if decoded.Code != api.CodeOK ||
			decoded.Data.User["id"] != "1234567890" ||
			decoded.Data.User["name"] != "张三" ||
			decoded.Data.User["provider"] != "feishu" ||
			decoded.Data.User["avatarUrl"] != "https://example.com/a.png" ||
			decoded.Data.User["email"] != "zhangsan@example.com" ||
			len(decoded.Data.User) != 5 {
			t.Fatalf("unexpected GET %s response: %+v", MePath, decoded)
		}
	})

	t.Run("maps unauthorized error to 401 AUTH_UNAUTHORIZED", func(t *testing.T) {
		svc := &stubUserAppService{
			meErr: apperr.Unauthorized(apperr.CodeAuthUnauthorized, "未登录或会话已失效", nil),
		}
		handler, _ := NewHandler(svc)
		router, _ := api.NewRouter(gin.TestMode, nil, handler)

		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, MePath, nil))
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("GET %s status = %d, want 401", MePath, rec.Code)
		}
		var body api.ResponseErr
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("json.Unmarshal() failed: %v", err)
		}
		if body.Code != apperr.CodeAuthUnauthorized {
			t.Fatalf("unexpected error body: %+v", body)
		}
	})
}
