package user

import (
	"bytes"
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
	meResult     appuser.CurrentUserResp
	meErr        error
	meCalls      int
	bindResult   appuser.WeReadBindingResp
	bindErr      error
	bindReq      appuser.BindWeReadReq
	unbindResult appuser.WeReadBindingResp
	unbindErr    error
	unbindCalls  int
}

func (s *stubUserAppService) GetCurrentUser(_ context.Context, _ appuser.CurrentUserReq) (appuser.CurrentUserResp, error) {
	s.meCalls++
	return s.meResult, s.meErr
}

func (s *stubUserAppService) BindWeReadKey(_ context.Context, req appuser.BindWeReadReq) (appuser.WeReadBindingResp, error) {
	s.bindReq = req
	return s.bindResult, s.bindErr
}

func (s *stubUserAppService) UnbindWeReadKey(_ context.Context, _ appuser.UnbindWeReadReq) (appuser.WeReadBindingResp, error) {
	s.unbindCalls++
	return s.unbindResult, s.unbindErr
}

func TestNewHandlerValidation(t *testing.T) {
	if _, err := NewHandler(nil); err == nil {
		t.Fatal("NewHandler(nil) expected error, got nil")
	}
}

func TestHandlerMe(t *testing.T) {
	t.Run("returns 200 OK with current user profile and weread binding summary", func(t *testing.T) {
		svc := &stubUserAppService{
			meResult: appuser.CurrentUserResp{
				User: appuser.CurrentUserView{
					ID:        "1234567890",
					Name:      "张三",
					Provider:  commonauth.ProviderFeishu,
					AvatarURL: "https://example.com/a.png",
					Email:     "zhangsan@example.com",
					WeRead: appuser.WeReadBindingView{
						Bound:     true,
						KeyMask:   "wrk-••••••••a1b2",
						UpdatedAt: "2026-12-15T06:30:00Z",
					},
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
		wereadMap, ok := decoded.Data.User["weread"].(map[string]any)
		if !ok {
			t.Fatalf("missing weread object in GET %s response: %+v", MePath, decoded)
		}
		if decoded.Code != api.CodeOK ||
			decoded.Data.User["id"] != "1234567890" ||
			decoded.Data.User["name"] != "张三" ||
			decoded.Data.User["provider"] != "feishu" ||
			decoded.Data.User["avatarUrl"] != "https://example.com/a.png" ||
			decoded.Data.User["email"] != "zhangsan@example.com" ||
			wereadMap["bound"] != true ||
			wereadMap["keyMask"] != "wrk-••••••••a1b2" ||
			wereadMap["updatedAt"] != "2026-12-15T06:30:00Z" ||
			len(decoded.Data.User) != 6 {
			t.Fatalf("unexpected GET %s response: %+v", MePath, decoded)
		}
	})

	t.Run("maps unauthorized kind to 401 AUTH_UNAUTHORIZED with centralized message", func(t *testing.T) {
		svc := &stubUserAppService{
			meErr: apperr.Of(apperr.KindAuthUnauthorized, nil),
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
		if body.Code != apperr.CodeAuthUnauthorized || body.Message != "未登录或会话已失效" {
			t.Fatalf("unexpected error body: %+v", body)
		}
	})
}

func TestHandlerWeReadBinding(t *testing.T) {
	t.Run("PUT /api/users/me/weread binds key and returns masked summary", func(t *testing.T) {
		svc := &stubUserAppService{
			bindResult: appuser.WeReadBindingResp{
				WeRead: appuser.WeReadBindingView{
					Bound:     true,
					KeyMask:   "wrk-••••••••1234",
					UpdatedAt: "2026-12-15T06:30:00Z",
				},
			},
		}
		handler, _ := NewHandler(svc)
		router, _ := api.NewRouter(gin.TestMode, nil, handler)

		req := httptest.NewRequest(http.MethodPut, MeWeReadPath, bytes.NewBufferString(`{"apiKey":"wrk-test1234"}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("PUT %s status = %d, want 200, body=%s", MeWeReadPath, rec.Code, rec.Body.String())
		}
		if svc.bindReq.APIKey != "wrk-test1234" {
			t.Fatalf("decoded apiKey = %q, want wrk-test1234", svc.bindReq.APIKey)
		}

		var decoded struct {
			Code string `json:"code"`
			Data struct {
				WeRead appuser.WeReadBindingView `json:"weread"`
			} `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &decoded); err != nil {
			t.Fatalf("json.Unmarshal() failed: %v", err)
		}
		if decoded.Code != api.CodeOK || !decoded.Data.WeRead.Bound || decoded.Data.WeRead.KeyMask != "wrk-••••••••1234" {
			t.Fatalf("unexpected PUT %s response: %+v", MeWeReadPath, decoded)
		}
	})

	t.Run("PUT /api/users/me/weread rejects malformed JSON with USER_INVALID_PARAMS", func(t *testing.T) {
		svc := &stubUserAppService{}
		handler, _ := NewHandler(svc)
		router, _ := api.NewRouter(gin.TestMode, nil, handler)

		req := httptest.NewRequest(http.MethodPut, MeWeReadPath, bytes.NewBufferString(`{invalid`))
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("PUT %s malformed status = %d, want 400", MeWeReadPath, rec.Code)
		}
		var body api.ResponseErr
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("json.Unmarshal() failed: %v", err)
		}
		if body.Code != apperr.CodeUserInvalidParams {
			t.Fatalf("malformed body code = %q, want %q", body.Code, apperr.CodeUserInvalidParams)
		}
	})

	t.Run("PUT /api/users/me/weread maps rejected key and upstream unavailable errors", func(t *testing.T) {
		for _, tc := range []struct {
			name       string
			bindErr    error
			wantStatus int
			wantCode   string
		}{
			{
				name:       "rejected key",
				bindErr:    apperr.Of(apperr.KindUserWeReadKeyRejected, nil),
				wantStatus: http.StatusBadRequest,
				wantCode:   apperr.CodeUserWeReadKeyInvalid,
			},
			{
				name:       "upstream unavailable",
				bindErr:    apperr.Of(apperr.KindUserWeReadUnavailable, nil),
				wantStatus: http.StatusBadGateway,
				wantCode:   apperr.CodeUserWeReadUnavailable,
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				svc := &stubUserAppService{bindErr: tc.bindErr}
				handler, _ := NewHandler(svc)
				router, _ := api.NewRouter(gin.TestMode, nil, handler)

				req := httptest.NewRequest(http.MethodPut, MeWeReadPath, bytes.NewBufferString(`{"apiKey":"wrk-test1234"}`))
				req.Header.Set("Content-Type", "application/json")
				rec := httptest.NewRecorder()
				router.ServeHTTP(rec, req)

				if rec.Code != tc.wantStatus {
					t.Fatalf("PUT %s status = %d, want %d, body=%s", MeWeReadPath, rec.Code, tc.wantStatus, rec.Body.String())
				}
				var body api.ResponseErr
				if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
					t.Fatalf("json.Unmarshal() failed: %v", err)
				}
				if body.Code != tc.wantCode || body.Message == "" {
					t.Fatalf("unexpected error body: %+v, want code=%q", body, tc.wantCode)
				}
			})
		}
	})

	t.Run("DELETE /api/users/me/weread unbinds key", func(t *testing.T) {
		svc := &stubUserAppService{
			unbindResult: appuser.WeReadBindingResp{
				WeRead: appuser.WeReadBindingView{Bound: false},
			},
		}
		handler, _ := NewHandler(svc)
		router, _ := api.NewRouter(gin.TestMode, nil, handler)

		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, MeWeReadPath, nil))

		if rec.Code != http.StatusOK || svc.unbindCalls != 1 {
			t.Fatalf("DELETE %s status=%d calls=%d, body=%s", MeWeReadPath, rec.Code, svc.unbindCalls, rec.Body.String())
		}
	})
}
