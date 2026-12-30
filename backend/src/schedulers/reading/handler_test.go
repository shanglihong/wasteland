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
	resp appreading.RefreshRanksResponse
	err  error
}

func (s *stubRankService) GetRankSnapshot(_ context.Context, _ appreading.GetRanksRequest) (appreading.RankSnapshotResponse, error) {
	return appreading.RankSnapshotResponse{}, nil
}

func (s *stubRankService) RefreshRankSnapshot(_ context.Context, _ appreading.RefreshRanksRequest) (appreading.RefreshRanksResponse, error) {
	return s.resp, s.err
}

type stubProgressService struct {
	resp    appreading.RefreshProgressResponse
	err     error
	lastReq appreading.RefreshProgressRequest
}

func (s *stubProgressService) GetProgressSnapshot(_ context.Context, _ appreading.GetProgressRequest) (appreading.ProgressSnapshotResponse, error) {
	return appreading.ProgressSnapshotResponse{}, nil
}

func (s *stubProgressService) RefreshProgressSnapshots(_ context.Context, req appreading.RefreshProgressRequest) (appreading.RefreshProgressResponse, error) {
	s.lastReq = req
	return s.resp, s.err
}

type stubNoteSyncService struct {
	resp    appreading.ScheduledSyncNotesResponse
	err     error
	lastReq appreading.ScheduledSyncNotesRequest
}

func (s *stubNoteSyncService) SyncBookNotes(_ context.Context, _ appreading.SyncBookNotesRequest) (appreading.SyncBookNotesResponse, error) {
	return appreading.SyncBookNotesResponse{}, nil
}

func (s *stubNoteSyncService) ScheduledSyncNotes(_ context.Context, req appreading.ScheduledSyncNotesRequest) (appreading.ScheduledSyncNotesResponse, error) {
	s.lastReq = req
	return s.resp, s.err
}

func TestHandler_RefreshRanksSuccessConflictAndUnavailable(t *testing.T) {
	if _, err := NewHandler(nil, &stubProgressService{}, &stubNoteSyncService{}); err == nil {
		t.Fatal("NewHandler(nil, progress, noteSync) expected error")
	}
	if _, err := NewHandler(&stubRankService{}, nil, &stubNoteSyncService{}); err == nil {
		t.Fatal("NewHandler(rank, nil, noteSync) expected error")
	}
	if _, err := NewHandler(&stubRankService{}, &stubProgressService{}, nil); err == nil {
		t.Fatal("NewHandler(rank, progress, nil) expected error")
	}

	svc := &stubRankService{
		resp: appreading.RefreshRanksResponse{
			UpdatedAt: "2026-12-14T06:00:00Z",
			ItemCount: 24,
		},
	}

	h, err := NewHandler(svc, &stubProgressService{}, &stubNoteSyncService{})
	if err != nil {
		t.Fatalf("NewHandler error: %v", err)
	}
	router, err := api.NewRouter(gin.TestMode, nil, h)
	if err != nil {
		t.Fatalf("NewRouter error: %v", err)
	}

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, RefreshRanksPath, nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d: %s", rec.Code, rec.Body.String())
	}

	var envelope struct {
		Code string                          `json:"code"`
		Data appreading.RefreshRanksResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("unmarshal response error: %v", err)
	}
	if envelope.Code != api.CodeOK || envelope.Data.ItemCount != 24 || envelope.Data.UpdatedAt != "2026-12-14T06:00:00Z" {
		t.Fatalf("unexpected response: %+v", envelope)
	}

	// 模拟并发重入 -> 409
	svc.err = apperr.Of(apperr.KindReadingRankRefreshInProgress, nil)
	recConflict := httptest.NewRecorder()
	router.ServeHTTP(recConflict, httptest.NewRequest(http.MethodPost, RefreshRanksPath, nil))
	if recConflict.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d", recConflict.Code)
	}

	// 模拟全部子榜不可用 -> 503
	svc.err = apperr.Of(apperr.KindReadingRankUnavailable, nil)
	recErr := httptest.NewRecorder()
	router.ServeHTTP(recErr, httptest.NewRequest(http.MethodPost, RefreshRanksPath, nil))
	if recErr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d", recErr.Code)
	}
}

func TestHandler_RefreshProgressAllAndSingleUser(t *testing.T) {
	progSvc := &stubProgressService{
		resp: appreading.RefreshProgressResponse{
			UpdatedAt:       "2026-12-16T10:00:00Z",
			TotalUsers:      3,
			SucceededUsers:  2,
			KeyInvalidUsers: 1,
		},
	}
	h, err := NewHandler(&stubRankService{}, progSvc, &stubNoteSyncService{})
	if err != nil {
		t.Fatalf("NewHandler error: %v", err)
	}
	router, err := api.NewRouter(gin.TestMode, nil, h)
	if err != nil {
		t.Fatalf("NewRouter error: %v", err)
	}

	// 全量刷新（无 user_id）
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, RefreshProgressPath, nil))
	if rec.Code != http.StatusOK || progSvc.lastReq.UserID != "" {
		t.Fatalf("full refresh status=%d userID=%q body=%s", rec.Code, progSvc.lastReq.UserID, rec.Body.String())
	}

	// 定向刷新指定 user_id
	recSingle := httptest.NewRecorder()
	router.ServeHTTP(recSingle, httptest.NewRequest(http.MethodPost, RefreshProgressPath+"?user_id=800001", nil))
	if recSingle.Code != http.StatusOK || progSvc.lastReq.UserID != "800001" {
		t.Fatalf("single refresh status=%d userID=%q body=%s", recSingle.Code, progSvc.lastReq.UserID, recSingle.Body.String())
	}

	// 并发冲突 -> 409
	progSvc.err = apperr.Of(apperr.KindReadingProgressRefreshInProgress, nil)
	recConflict := httptest.NewRecorder()
	router.ServeHTTP(recConflict, httptest.NewRequest(http.MethodPost, RefreshProgressPath, nil))
	if recConflict.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d", recConflict.Code)
	}
}

func TestHandler_SyncNotesAllAndTargeted(t *testing.T) {
	noteSvc := &stubNoteSyncService{
		resp: appreading.ScheduledSyncNotesResponse{
			UpdatedAt:         "2026-12-29T16:00:00Z",
			TotalUsers:        2,
			SyncedUsers:       2,
			TotalCreatedNotes: 7,
		},
	}
	h, err := NewHandler(&stubRankService{}, &stubProgressService{}, noteSvc)
	if err != nil {
		t.Fatalf("NewHandler error: %v", err)
	}
	router, err := api.NewRouter(gin.TestMode, nil, h)
	if err != nil {
		t.Fatalf("NewRouter error: %v", err)
	}

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, SyncNotesPath, nil))
	if rec.Code != http.StatusOK || noteSvc.lastReq.Source != "" || noteSvc.lastReq.UserID != "" {
		t.Fatalf("full sync notes status=%d req=%+v", rec.Code, noteSvc.lastReq)
	}

	recTarget := httptest.NewRecorder()
	router.ServeHTTP(recTarget, httptest.NewRequest(http.MethodPost, SyncNotesPath+"?source=weread&user_id=800001", nil))
	if recTarget.Code != http.StatusOK || noteSvc.lastReq.Source != "weread" || noteSvc.lastReq.UserID != "800001" {
		t.Fatalf("targeted sync notes status=%d req=%+v", recTarget.Code, noteSvc.lastReq)
	}

	noteSvc.err = apperr.Of(apperr.KindReadingNotesSyncInProgress, nil)
	recBusy := httptest.NewRecorder()
	router.ServeHTTP(recBusy, httptest.NewRequest(http.MethodPost, SyncNotesPath, nil))
	if recBusy.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d", recBusy.Code)
	}
}
