package reading

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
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

type stubProgressService struct {
	resp appreading.ProgressSnapshotResponse
	err  error
}

func (s *stubProgressService) GetProgressSnapshot(_ context.Context, _ appreading.GetProgressRequest) (appreading.ProgressSnapshotResponse, error) {
	return s.resp, s.err
}

func (s *stubProgressService) RefreshProgressSnapshots(_ context.Context, _ appreading.RefreshProgressRequest) (appreading.RefreshProgressResponse, error) {
	return appreading.RefreshProgressResponse{}, nil
}

type stubShelfService struct {
	gotSearchReq        appreading.SearchWeReadBooksRequest
	gotListReq          appreading.ListShelfBooksRequest
	gotGetBookID        string
	gotAddReq           appreading.AddShelfBookRequest
	gotStatusReq        appreading.UpdateShelfBookStatusRequest
	gotGoalReq          appreading.UpdateShelfBookGoalRequest
	gotTagsReq          appreading.ReplaceShelfBookTagsRequest
	gotDelBookID        string
	gotCreateConceptReq appreading.CreateBookConceptRequest
	gotUpdateConceptReq appreading.UpdateBookConceptRequest
	gotDelConceptReq    appreading.DeleteBookConceptRequest
	gotRenameReq        appreading.RenameShelfTagRequest
	gotDelTagID         string
	gotConnectors       bool
	gotWeReadImportReq  appreading.UpdateWeReadImportConnectorRequest

	searchResp     appreading.SearchWeReadBooksResponse
	listResp       appreading.ListShelfBooksResponse
	detailResp     appreading.ShelfBookDetailDTO
	bookResp       appreading.ShelfBookDTO
	conceptResp    appreading.BookConceptDTO
	tagResp        appreading.ShelfTagDTO
	tagsResp       appreading.ListShelfTagsResponse
	connectorsResp appreading.ReadingConnectorsResponse
	err            error
}

func (s *stubShelfService) SearchWeReadBooks(_ context.Context, req appreading.SearchWeReadBooksRequest) (appreading.SearchWeReadBooksResponse, error) {
	s.gotSearchReq = req
	return s.searchResp, s.err
}
func (s *stubShelfService) ListBooks(_ context.Context, req appreading.ListShelfBooksRequest) (appreading.ListShelfBooksResponse, error) {
	s.gotListReq = req
	return s.listResp, s.err
}
func (s *stubShelfService) AddBook(_ context.Context, req appreading.AddShelfBookRequest) (appreading.ShelfBookDTO, error) {
	s.gotAddReq = req
	return s.bookResp, s.err
}
func (s *stubShelfService) UpdateBookStatus(_ context.Context, req appreading.UpdateShelfBookStatusRequest) (appreading.ShelfBookDTO, error) {
	s.gotStatusReq = req
	return s.bookResp, s.err
}
func (s *stubShelfService) ReplaceBookTags(_ context.Context, req appreading.ReplaceShelfBookTagsRequest) (appreading.ShelfBookDTO, error) {
	s.gotTagsReq = req
	return s.bookResp, s.err
}
func (s *stubShelfService) DeleteBook(_ context.Context, req appreading.DeleteShelfBookRequest) (appreading.DeleteShelfBookResponse, error) {
	s.gotDelBookID = req.BookID
	return appreading.DeleteShelfBookResponse{BookID: req.BookID}, s.err
}
func (s *stubShelfService) GetBook(_ context.Context, req appreading.GetShelfBookRequest) (appreading.ShelfBookDetailDTO, error) {
	s.gotGetBookID = req.BookID
	return s.detailResp, s.err
}
func (s *stubShelfService) UpdateBookGoal(_ context.Context, req appreading.UpdateShelfBookGoalRequest) (appreading.ShelfBookDTO, error) {
	s.gotGoalReq = req
	return s.bookResp, s.err
}
func (s *stubShelfService) CreateConcept(_ context.Context, req appreading.CreateBookConceptRequest) (appreading.BookConceptDTO, error) {
	s.gotCreateConceptReq = req
	return s.conceptResp, s.err
}
func (s *stubShelfService) UpdateConcept(_ context.Context, req appreading.UpdateBookConceptRequest) (appreading.BookConceptDTO, error) {
	s.gotUpdateConceptReq = req
	return s.conceptResp, s.err
}
func (s *stubShelfService) DeleteConcept(_ context.Context, req appreading.DeleteBookConceptRequest) (appreading.DeleteBookConceptResponse, error) {
	s.gotDelConceptReq = req
	return appreading.DeleteBookConceptResponse{ConceptID: req.ConceptID}, s.err
}
func (s *stubShelfService) ListTags(_ context.Context, _ appreading.ListShelfTagsRequest) (appreading.ListShelfTagsResponse, error) {
	return s.tagsResp, s.err
}
func (s *stubShelfService) CreateTag(_ context.Context, _ appreading.CreateShelfTagRequest) (appreading.ShelfTagDTO, error) {
	return s.tagResp, s.err
}
func (s *stubShelfService) RenameTag(_ context.Context, req appreading.RenameShelfTagRequest) (appreading.ShelfTagDTO, error) {
	s.gotRenameReq = req
	return s.tagResp, s.err
}
func (s *stubShelfService) DeleteTag(_ context.Context, req appreading.DeleteShelfTagRequest) (appreading.DeleteShelfTagResponse, error) {
	s.gotDelTagID = req.TagID
	return appreading.DeleteShelfTagResponse{TagID: req.TagID}, s.err
}
func (s *stubShelfService) GetConnectors(_ context.Context, _ appreading.GetReadingConnectorsRequest) (appreading.ReadingConnectorsResponse, error) {
	s.gotConnectors = true
	return s.connectorsResp, s.err
}
func (s *stubShelfService) UpdateWeReadImportConnector(_ context.Context, req appreading.UpdateWeReadImportConnectorRequest) (appreading.ReadingConnectorsResponse, error) {
	s.gotWeReadImportReq = req
	return s.connectorsResp, s.err
}
func (s *stubShelfService) InvalidateUserWeReadShelf(_ context.Context, _ string) error {
	return nil
}

type stubMindmapService struct {
	gotGetBookID string
	gotSaveReq   appreading.SaveBookMindmapRequest
	resp         appreading.BookMindmapDTO
	err          error
}

func (s *stubMindmapService) GetMindmap(_ context.Context, req appreading.GetBookMindmapRequest) (appreading.BookMindmapDTO, error) {
	s.gotGetBookID = req.BookID
	return s.resp, s.err
}

func (s *stubMindmapService) SaveMindmap(_ context.Context, req appreading.SaveBookMindmapRequest) (appreading.BookMindmapDTO, error) {
	s.gotSaveReq = req
	return s.resp, s.err
}

type stubNoteSyncService struct {
	gotManualReq appreading.SyncBookNotesRequest
	manualResp   appreading.SyncBookNotesResponse
	err          error
}

func (s *stubNoteSyncService) SyncBookNotes(_ context.Context, req appreading.SyncBookNotesRequest) (appreading.SyncBookNotesResponse, error) {
	s.gotManualReq = req
	return s.manualResp, s.err
}

func (s *stubNoteSyncService) ScheduledSyncNotes(_ context.Context, _ appreading.ScheduledSyncNotesRequest) (appreading.ScheduledSyncNotesResponse, error) {
	return appreading.ScheduledSyncNotesResponse{}, nil
}

func TestHandler_ValidationAndRanksRoute(t *testing.T) {
	if _, err := NewHandler(nil, &stubProgressService{}, &stubShelfService{}, &stubMindmapService{}, &stubNoteSyncService{}); err == nil {
		t.Fatal("expected error for nil rankService")
	}
	if _, err := NewHandler(&stubRankService{}, nil, &stubShelfService{}, &stubMindmapService{}, &stubNoteSyncService{}); err == nil {
		t.Fatal("expected error for nil progressService")
	}
	if _, err := NewHandler(&stubRankService{}, &stubProgressService{}, nil, &stubMindmapService{}, &stubNoteSyncService{}); err == nil {
		t.Fatal("expected error for nil shelfService")
	}
	if _, err := NewHandler(&stubRankService{}, &stubProgressService{}, &stubShelfService{}, nil, &stubNoteSyncService{}); err == nil {
		t.Fatal("expected error for nil mindmapService")
	}
	if _, err := NewHandler(&stubRankService{}, &stubProgressService{}, &stubShelfService{}, &stubMindmapService{}, nil); err == nil {
		t.Fatal("expected error for nil noteSyncService")
	}

	rankSvc := &stubRankService{err: apperr.Of(apperr.KindReadingRankUnavailable, nil)}
	h, err := NewHandler(rankSvc, &stubProgressService{}, &stubShelfService{}, &stubMindmapService{}, &stubNoteSyncService{})
	if err != nil {
		t.Fatalf("NewHandler() error: %v", err)
	}
	router, _ := api.NewRouter(gin.TestMode, nil, h)

	recErr := httptest.NewRecorder()
	router.ServeHTTP(recErr, httptest.NewRequest(http.MethodGet, RanksPath, nil))
	if recErr.Code != http.StatusServiceUnavailable {
		t.Fatalf("GET %s status = %d, want 503", RanksPath, recErr.Code)
	}
	var errResp api.ResponseErr
	if err := json.Unmarshal(recErr.Body.Bytes(), &errResp); err != nil || errResp.Code != apperr.CodeReadingRankUnavailable {
		t.Fatalf("GET %s body = %s, want READING_RANK_UNAVAILABLE", RanksPath, recErr.Body.String())
	}
}

func TestHandler_ShelfAndWeReadSearchRoutes(t *testing.T) {
	shelfSvc := &stubShelfService{
		searchResp: appreading.SearchWeReadBooksResponse{
			Items: []appreading.WeReadBookItemDTO{{SourceBookID: "w1", Title: "置身事内", InShelf: false}},
		},
		listResp: appreading.ListShelfBooksResponse{
			Counts: appreading.ShelfStatusCountsDTO{All: 1, Reading: 1},
			Items:  []appreading.ShelfBookDTO{{BookID: "bk_1", Title: "置身事内"}},
		},
		bookResp: appreading.ShelfBookDTO{BookID: "bk_1", Title: "置身事内", ShelfStatus: "finished"},
		tagResp:  appreading.ShelfTagDTO{TagID: "tag_1", Name: "宏观经济"},
		tagsResp: appreading.ListShelfTagsResponse{Items: []appreading.ShelfTagDTO{{TagID: "tag_1", Name: "经济学", BookCount: 1}}},
	}

	mindmapSvc := &stubMindmapService{
		resp: appreading.BookMindmapDTO{
			BookID:    "bk_1",
			Version:   2,
			NodeCount: 3,
			Data:      json.RawMessage(`{"nodeData":{"id":"root","topic":"置身事内"}}`),
		},
	}

	noteSyncSvc := &stubNoteSyncService{
		manualResp: appreading.SyncBookNotesResponse{
			BookID:             "bk_1",
			Source:             "weread",
			CreatedCount:       4,
			SkippedCount:       12,
			FolderCreatedCount: 1,
			SyncedAt:           "2026-12-29T15:30:00Z",
		},
	}

	h, err := NewHandler(&stubRankService{}, &stubProgressService{}, shelfSvc, mindmapSvc, noteSyncSvc)
	if err != nil {
		t.Fatalf("NewHandler() error: %v", err)
	}
	router, _ := api.NewRouter(gin.TestMode, nil, h)

	// 1. 搜索微信读书书架（含 keyword 与 refresh）
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, WeReadBooksPath+"?keyword=置身&refresh=true", nil))
	if rec.Code != http.StatusOK || shelfSvc.gotSearchReq.Keyword != "置身" || !shelfSvc.gotSearchReq.Refresh {
		t.Fatalf("GET weread books = (%d, req=%+v)", rec.Code, shelfSvc.gotSearchReq)
	}

	// 非法 refresh 返回 400
	recBad := httptest.NewRecorder()
	router.ServeHTTP(recBad, httptest.NewRequest(http.MethodGet, WeReadBooksPath+"?refresh=notabool", nil))
	if recBad.Code != http.StatusBadRequest {
		t.Fatalf("GET weread books invalid refresh status = %d, want 400", recBad.Code)
	}

	// 2. 书架列表（status + 多选 tagIds + keyword）
	recList := httptest.NewRecorder()
	router.ServeHTTP(recList, httptest.NewRequest(http.MethodGet, ShelfBooksPath+"?status=reading&tagIds=t1,t2&keyword=兰小欢", nil))
	if recList.Code != http.StatusOK || shelfSvc.gotListReq.Status != "reading" || len(shelfSvc.gotListReq.TagIDs) != 2 || shelfSvc.gotListReq.Keyword != "兰小欢" {
		t.Fatalf("GET shelf books = (%d, req=%+v)", recList.Code, shelfSvc.gotListReq)
	}

	// 3. 入架
	recAdd := httptest.NewRecorder()
	reqAdd := httptest.NewRequest(http.MethodPost, ShelfBooksPath, strings.NewReader(`{"sourceBookId":"w1","readingGoal":"理解财政"}`))
	reqAdd.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(recAdd, reqAdd)
	if recAdd.Code != http.StatusOK || shelfSvc.gotAddReq.SourceBookID != "w1" || shelfSvc.gotAddReq.ReadingGoal != "理解财政" {
		t.Fatalf("POST shelf books = (%d, req=%+v)", recAdd.Code, shelfSvc.gotAddReq)
	}

	// 4. 切换状态、覆盖标签、删除书籍
	recStatus := httptest.NewRecorder()
	reqStatus := httptest.NewRequest(http.MethodPatch, "/api/reading/shelf/books/bk_1/status", strings.NewReader(`{"status":"finished"}`))
	reqStatus.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(recStatus, reqStatus)
	if recStatus.Code != http.StatusOK || shelfSvc.gotStatusReq.BookID != "bk_1" || shelfSvc.gotStatusReq.Status != "finished" {
		t.Fatalf("PATCH status = (%d, req=%+v)", recStatus.Code, shelfSvc.gotStatusReq)
	}

	recTags := httptest.NewRecorder()
	reqTags := httptest.NewRequest(http.MethodPut, "/api/reading/shelf/books/bk_1/tags", strings.NewReader(`{"tagIds":["t1","t2"]}`))
	reqTags.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(recTags, reqTags)
	if recTags.Code != http.StatusOK || shelfSvc.gotTagsReq.BookID != "bk_1" || len(shelfSvc.gotTagsReq.TagIDs) != 2 {
		t.Fatalf("PUT tags = (%d, req=%+v)", recTags.Code, shelfSvc.gotTagsReq)
	}

	recDel := httptest.NewRecorder()
	router.ServeHTTP(recDel, httptest.NewRequest(http.MethodDelete, "/api/reading/shelf/books/bk_1", nil))
	if recDel.Code != http.StatusOK || shelfSvc.gotDelBookID != "bk_1" {
		t.Fatalf("DELETE book = (%d, id=%q)", recDel.Code, shelfSvc.gotDelBookID)
	}

	// 5. 标签重命名与删除
	recRename := httptest.NewRecorder()
	reqRename := httptest.NewRequest(http.MethodPatch, "/api/reading/shelf/tags/tag_1", strings.NewReader(`{"name":"宏观经济"}`))
	reqRename.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(recRename, reqRename)
	if recRename.Code != http.StatusOK || shelfSvc.gotRenameReq.TagID != "tag_1" || shelfSvc.gotRenameReq.Name != "宏观经济" {
		t.Fatalf("PATCH tag = (%d, req=%+v)", recRename.Code, shelfSvc.gotRenameReq)
	}

	recDelTag := httptest.NewRecorder()
	router.ServeHTTP(recDelTag, httptest.NewRequest(http.MethodDelete, "/api/reading/shelf/tags/tag_1", nil))
	if recDelTag.Code != http.StatusOK || shelfSvc.gotDelTagID != "tag_1" {
		t.Fatalf("DELETE tag = (%d, id=%q)", recDelTag.Code, shelfSvc.gotDelTagID)
	}

	// 6. 单书主页详情、更新阅读目标、核心概念 CRUD
	recGet := httptest.NewRecorder()
	router.ServeHTTP(recGet, httptest.NewRequest(http.MethodGet, "/api/reading/shelf/books/bk_1", nil))
	if recGet.Code != http.StatusOK || shelfSvc.gotGetBookID != "bk_1" {
		t.Fatalf("GET book detail = (%d, id=%q)", recGet.Code, shelfSvc.gotGetBookID)
	}

	recGoal := httptest.NewRecorder()
	reqGoal := httptest.NewRequest(http.MethodPatch, "/api/reading/shelf/books/bk_1/goal", strings.NewReader(`{"readingGoal":"深化财税理解"}`))
	reqGoal.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(recGoal, reqGoal)
	if recGoal.Code != http.StatusOK || shelfSvc.gotGoalReq.BookID != "bk_1" || shelfSvc.gotGoalReq.ReadingGoal != "深化财税理解" {
		t.Fatalf("PATCH goal = (%d, req=%+v)", recGoal.Code, shelfSvc.gotGoalReq)
	}

	recCreateConcept := httptest.NewRecorder()
	reqCreateConcept := httptest.NewRequest(http.MethodPost, "/api/reading/shelf/books/bk_1/concepts", strings.NewReader(`{"name":"分税制","description":"1994改革"}`))
	reqCreateConcept.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(recCreateConcept, reqCreateConcept)
	if recCreateConcept.Code != http.StatusOK || shelfSvc.gotCreateConceptReq.BookID != "bk_1" || shelfSvc.gotCreateConceptReq.Name != "分税制" {
		t.Fatalf("POST concept = (%d, req=%+v)", recCreateConcept.Code, shelfSvc.gotCreateConceptReq)
	}

	recUpdateConcept := httptest.NewRecorder()
	reqUpdateConcept := httptest.NewRequest(http.MethodPatch, "/api/reading/shelf/books/bk_1/concepts/c_1", strings.NewReader(`{"name":"土地财政","description":"新说明"}`))
	reqUpdateConcept.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(recUpdateConcept, reqUpdateConcept)
	if recUpdateConcept.Code != http.StatusOK || shelfSvc.gotUpdateConceptReq.BookID != "bk_1" || shelfSvc.gotUpdateConceptReq.ConceptID != "c_1" || shelfSvc.gotUpdateConceptReq.Name != "土地财政" {
		t.Fatalf("PATCH concept = (%d, req=%+v)", recUpdateConcept.Code, shelfSvc.gotUpdateConceptReq)
	}

	recDelConcept := httptest.NewRecorder()
	router.ServeHTTP(recDelConcept, httptest.NewRequest(http.MethodDelete, "/api/reading/shelf/books/bk_1/concepts/c_1", nil))
	if recDelConcept.Code != http.StatusOK || shelfSvc.gotDelConceptReq.BookID != "bk_1" || shelfSvc.gotDelConceptReq.ConceptID != "c_1" {
		t.Fatalf("DELETE concept = (%d, req=%+v)", recDelConcept.Code, shelfSvc.gotDelConceptReq)
	}

	// 7. 阅读连接器配置查询与更新
	recGetConn := httptest.NewRecorder()
	router.ServeHTTP(recGetConn, httptest.NewRequest(http.MethodGet, ConnectorsPath, nil))
	if recGetConn.Code != http.StatusOK || !shelfSvc.gotConnectors {
		t.Fatalf("GET connectors = (%d, called=%v)", recGetConn.Code, shelfSvc.gotConnectors)
	}

	recPutConn := httptest.NewRecorder()
	reqPutConn := httptest.NewRequest(http.MethodPut, WeReadImportConnectorPath, strings.NewReader(`{"enabled":true}`))
	reqPutConn.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(recPutConn, reqPutConn)
	if recPutConn.Code != http.StatusOK || shelfSvc.gotWeReadImportReq.Enabled == nil || !*shelfSvc.gotWeReadImportReq.Enabled {
		t.Fatalf("PUT weread-import connector = (%d, req=%+v)", recPutConn.Code, shelfSvc.gotWeReadImportReq)
	}

	// 8. 书籍全局思维导图查询、保存（含大负载 > 64KB）与 409 版本冲突
	recGetMap := httptest.NewRecorder()
	router.ServeHTTP(recGetMap, httptest.NewRequest(http.MethodGet, "/api/reading/shelf/books/bk_1/mindmap", nil))
	if recGetMap.Code != http.StatusOK || mindmapSvc.gotGetBookID != "bk_1" {
		t.Fatalf("GET mindmap = (%d, bookID=%q)", recGetMap.Code, mindmapSvc.gotGetBookID)
	}

	largeTopic := strings.Repeat("a", 70*1024)
	recPutMap := httptest.NewRecorder()
	reqPutMap := httptest.NewRequest(http.MethodPut, "/api/reading/shelf/books/bk_1/mindmap", strings.NewReader(`{"version":1,"force":false,"data":{"nodeData":{"id":"root","topic":"`+largeTopic+`"}}}`))
	reqPutMap.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(recPutMap, reqPutMap)
	if recPutMap.Code != http.StatusOK || mindmapSvc.gotSaveReq.BookID != "bk_1" || mindmapSvc.gotSaveReq.Version != 1 {
		t.Fatalf("PUT mindmap (>64KB) = (%d, bookID=%q, version=%d)", recPutMap.Code, mindmapSvc.gotSaveReq.BookID, mindmapSvc.gotSaveReq.Version)
	}

	mindmapSvc.err = apperr.Of(apperr.KindReadingMindmapVersionConflict, nil)
	recConflict := httptest.NewRecorder()
	reqConflict := httptest.NewRequest(http.MethodPut, "/api/reading/shelf/books/bk_1/mindmap", strings.NewReader(`{"version":1,"data":{"nodeData":{"id":"root","topic":"old"}}}`))
	reqConflict.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(recConflict, reqConflict)
	if recConflict.Code != http.StatusConflict {
		t.Fatalf("PUT mindmap conflict status = %d, want 409", recConflict.Code)
	}
	var conflictResp api.ResponseErr
	if err := json.Unmarshal(recConflict.Body.Bytes(), &conflictResp); err != nil || conflictResp.Code != apperr.CodeReadingMindmapVersionConflict {
		t.Fatalf("PUT mindmap conflict body = %s, want READING_MINDMAP_VERSION_CONFLICT", recConflict.Body.String())
	}

	// 9. 手动同步单书外部笔记（空请求体、指定 source、并发冲突 409）
	recSyncEmpty := httptest.NewRecorder()
	router.ServeHTTP(recSyncEmpty, httptest.NewRequest(http.MethodPost, "/api/reading/shelf/books/bk_1/notes/sync", nil))
	if recSyncEmpty.Code != http.StatusOK || noteSyncSvc.gotManualReq.BookID != "bk_1" || noteSyncSvc.gotManualReq.Source != "" {
		t.Fatalf("POST notes/sync empty body = (%d, req=%+v)", recSyncEmpty.Code, noteSyncSvc.gotManualReq)
	}

	recSyncExplicit := httptest.NewRecorder()
	reqSyncExplicit := httptest.NewRequest(http.MethodPost, "/api/reading/shelf/books/bk_1/notes/sync", strings.NewReader(`{"source":"weread"}`))
	reqSyncExplicit.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(recSyncExplicit, reqSyncExplicit)
	if recSyncExplicit.Code != http.StatusOK || noteSyncSvc.gotManualReq.Source != "weread" {
		t.Fatalf("POST notes/sync explicit = (%d, req=%+v)", recSyncExplicit.Code, noteSyncSvc.gotManualReq)
	}

	noteSyncSvc.err = apperr.Of(apperr.KindReadingNotesSyncInProgress, nil)
	recSyncBusy := httptest.NewRecorder()
	router.ServeHTTP(recSyncBusy, httptest.NewRequest(http.MethodPost, "/api/reading/shelf/books/bk_1/notes/sync", nil))
	if recSyncBusy.Code != http.StatusConflict {
		t.Fatalf("POST notes/sync busy status = %d, want 409", recSyncBusy.Code)
	}
}
