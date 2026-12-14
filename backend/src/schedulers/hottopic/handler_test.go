package hottopic

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/shanglihong/wasteland/backend/src/api"
	apphottopic "github.com/shanglihong/wasteland/backend/src/application/hottopic"
	"github.com/shanglihong/wasteland/backend/src/common/apperr"
)

type stubHotTopicService struct {
	resp apphottopic.RefreshSnapshotResponse
	err  error
}

func (s *stubHotTopicService) GetSnapshot(_ context.Context, _ apphottopic.GetSnapshotRequest) (apphottopic.SnapshotResponse, error) {
	return apphottopic.SnapshotResponse{}, nil
}

func (s *stubHotTopicService) RefreshSnapshot(_ context.Context, _ apphottopic.RefreshSnapshotRequest) (apphottopic.RefreshSnapshotResponse, error) {
	return s.resp, s.err
}

func TestHandler_RefreshSuccessAndUnavailable(t *testing.T) {
	svc := &stubHotTopicService{
		resp: apphottopic.RefreshSnapshotResponse{
			UpdatedAt: "2026-12-14T12:00:00Z",
			ItemCount: 16,
		},
	}

	h, err := NewHandler(svc)
	if err != nil {
		t.Fatalf("NewHandler error: %v", err)
	}
	router, err := api.NewRouter(gin.TestMode, nil, h)
	if err != nil {
		t.Fatalf("NewRouter error: %v", err)
	}

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, RefreshPath, nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d: %s", rec.Code, rec.Body.String())
	}

	var envelope struct {
		Code string                              `json:"code"`
		Data apphottopic.RefreshSnapshotResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("unmarshal response error: %v", err)
	}
	if envelope.Code != api.CodeOK || envelope.Data.ItemCount != 16 {
		t.Fatalf("unexpected response: %+v", envelope)
	}

	// 模拟全部信源不可用 -> 503
	svc.err = apperr.ServiceUnavailable(apperr.CodeHotTopicUnavailable, "所有热点信息源暂时不可用", nil)
	recErr := httptest.NewRecorder()
	router.ServeHTTP(recErr, httptest.NewRequest(http.MethodPost, RefreshPath, nil))
	if recErr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d", recErr.Code)
	}
}
