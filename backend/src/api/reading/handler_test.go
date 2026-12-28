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
	gotSearchReq appreading.SearchWeReadBooksRequest
	gotListReq   appreading.ListShelfBooksRequest
	gotAddReq    appreading.AddShelfBookRequest
	gotStatusReq appreading.UpdateShelfBookStatusRequest
	gotTagsReq   appreading.ReplaceShelfBookTagsRequest
	gotDelBookID string
	gotRenameReq appreading.RenameShelfTagRequest
	gotDelTagID  string

	searchResp appreading.SearchWeReadBooksResponse
	listResp   appreading.ListShelfBooksResponse
	bookResp   appreading.ShelfBookDTO
	tagResp    appreading.ShelfTagDTO
	tagsResp   appreading.ListShelfTagsResponse
	err        error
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
func (s *stubShelfService) InvalidateUserWeReadShelf(_ context.Context, _ string) error {
	return nil
}

func TestHandler_ValidationAndRanksRoute(t *testing.T) {
	if _, err := NewHandler(nil, &stubProgressService{}, &stubShelfService{}); err == nil {
		t.Fatal("expected error for nil rankService")
	}
	if _, err := NewHandler(&stubRankService{}, nil, &stubShelfService{}); err == nil {
		t.Fatal("expected error for nil progressService")
	}
	if _, err := NewHandler(&stubRankService{}, &stubProgressService{}, nil); err == nil {
		t.Fatal("expected error for nil shelfService")
	}

	rankSvc := &stubRankService{err: apperr.Of(apperr.KindReadingRankUnavailable, nil)}
	h, err := NewHandler(rankSvc, &stubProgressService{}, &stubShelfService{})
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

	h, err := NewHandler(&stubRankService{}, &stubProgressService{}, shelfSvc)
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
}
