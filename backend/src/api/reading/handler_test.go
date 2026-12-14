package reading

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/shanglihong/wasteland/backend/src/api"
	appreading "github.com/shanglihong/wasteland/backend/src/application/reading"
	"github.com/shanglihong/wasteland/backend/src/common/apperr"
)

type stubRankService struct {
	resp appreading.RankSnapshotResponse
	err  error
}

func (s *stubRankService) GetRankSnapshot(_ context.Context, _ appreading.GetRanksRequest) (appreading.RankSnapshotResponse, error) {
	return s.resp, s.err
}

func (s *stubRankService) RefreshRankSnapshot(_ context.Context, _ appreading.RefreshRanksRequest) (appreading.RefreshRanksResponse, error) {
	return appreading.RefreshRanksResponse{}, nil
}

func TestHandler_GetReadingRanksSuccessAndUnavailable(t *testing.T) {
	if _, err := NewHandler(nil); err == nil {
		t.Fatal("NewHandler(nil) expected error")
	}

	svc := &stubRankService{
		resp: appreading.RankSnapshotResponse{
			UpdatedAt: "2026-12-14T06:00:00Z",
			Categories: []appreading.RankCategoryDTO{
				{ID: "rising", Label: "飙升"},
				{ID: "hot-search", Label: "热搜"},
				{ID: "new-books", Label: "新书"},
			},
			Items: []appreading.RankItemDTO{
				{
					ID:          "rising:3300157198",
					BookID:      "3300157198",
					CategoryID:  "rising",
					Rank:        1,
					Title:       "悲惨世界",
					Author:      "[法]维克多·雨果",
					Cover:       "https://cdn.weread.qq.com/cover/1.jpg",
					Genre:       "外国文学",
					RatingLabel: "推荐值 94%",
					Summary:     "经典长篇小说",
					Signal:      &appreading.RankSignalDTO{Type: "rising", Label: "5"},
					URL:         "https://weread.qq.com/web/reader/abc",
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

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, RanksPath, nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d: %s", rec.Code, rec.Body.String())
	}

	var envelope struct {
		Code string                          `json:"code"`
		Data appreading.RankSnapshotResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("unmarshal response error: %v", err)
	}
	if envelope.Code != api.CodeOK || len(envelope.Data.Items) != 1 || envelope.Data.Items[0].BookID != "3300157198" ||
		envelope.Data.Items[0].Cover != "https://cdn.weread.qq.com/cover/1.jpg" {
		t.Fatalf("unexpected response payload: %+v", envelope)
	}

	// 测试 503 场景
	svc.err = apperr.ServiceUnavailable(apperr.CodeReadingRankUnavailable, "阅读榜单正在更新中，请稍后重试", nil)
	recErr := httptest.NewRecorder()
	router.ServeHTTP(recErr, httptest.NewRequest(http.MethodGet, RanksPath, nil))
	if recErr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d: %s", recErr.Code, recErr.Body.String())
	}
	var errResp api.ResponseErr
	if err := json.Unmarshal(recErr.Body.Bytes(), &errResp); err != nil {
		t.Fatalf("unmarshal error response: %v", err)
	}
	if errResp.Code != apperr.CodeReadingRankUnavailable {
		t.Fatalf("expected code %s, got %s", apperr.CodeReadingRankUnavailable, errResp.Code)
	}
}
