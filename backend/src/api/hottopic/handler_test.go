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

type stubAppService struct {
	resp apphottopic.SnapshotResponse
	err  error
}

func (s *stubAppService) GetSnapshot(_ context.Context, _ apphottopic.GetSnapshotRequest) (apphottopic.SnapshotResponse, error) {
	return s.resp, s.err
}

func (s *stubAppService) RefreshSnapshot(_ context.Context, _ apphottopic.RefreshSnapshotRequest) (apphottopic.RefreshSnapshotResponse, error) {
	return apphottopic.RefreshSnapshotResponse{}, nil
}

func TestHandler_GetHotTopicsSuccessAndUnavailable(t *testing.T) {
	svc := &stubAppService{
		resp: apphottopic.SnapshotResponse{
			UpdatedAt: "2026-12-14T12:00:00Z",
			Categories: []apphottopic.CategoryDTO{
				{ID: "news", Label: "新闻"},
				{ID: "tech", Label: "科技"},
			},
			Items: []apphottopic.TopicItemDTO{
				{
					ID:         "thepaper:1",
					CategoryID: "news",
					Rank:       1,
					Title:      "示例新闻",
					Source:     "澎湃新闻",
					Signal:     &apphottopic.SignalDTO{Type: "new", Label: "新"},
					URL:        "https://thepaper.cn/1",
				},
			},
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

	req := httptest.NewRequest(http.MethodGet, ListPath, nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d: %s", rec.Code, rec.Body.String())
	}

	var envelope struct {
		Code string                       `json:"code"`
		Data apphottopic.SnapshotResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("unmarshal response error: %v", err)
	}
	if envelope.Code != api.CodeOK || len(envelope.Data.Items) != 1 || envelope.Data.Items[0].ID != "thepaper:1" {
		t.Fatalf("unexpected response payload: %+v", envelope)
	}

	// 测试 503 场景
	svc.err = apperr.ServiceUnavailable(apperr.CodeHotTopicUnavailable, "热点榜单正在更新中，请稍后重试", nil)
	rec2 := httptest.NewRecorder()
	router.ServeHTTP(rec2, httptest.NewRequest(http.MethodGet, ListPath, nil))
	if rec2.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d: %s", rec2.Code, rec2.Body.String())
	}
	var errResp api.ResponseErr
	if err := json.Unmarshal(rec2.Body.Bytes(), &errResp); err != nil {
		t.Fatalf("unmarshal error response: %v", err)
	}
	if errResp.Code != apperr.CodeHotTopicUnavailable {
		t.Fatalf("expected code %s, got %s", apperr.CodeHotTopicUnavailable, errResp.Code)
	}
}
