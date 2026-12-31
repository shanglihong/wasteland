package weread

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/shanglihong/wasteland/backend/src/common/config"
	domainnote "github.com/shanglihong/wasteland/backend/src/domain/reading/note"
)

func newTestNoteFetcher(t *testing.T, fn roundTripFunc) *NoteFetcher {
	t.Helper()
	return newTestNoteFetcherWithCache(t, fn, nil)
}

func newTestNoteFetcherWithCache(t *testing.T, fn roundTripFunc, cache domainnote.ExternalBookChapterCache) *NoteFetcher {
	t.Helper()
	gateway, err := NewGatewayClient(config.WeReadConfig{
		GatewayURL:   "https://i.weread.qq.com/api/agent/gateway",
		SkillVersion: "1.0.7",
		HTTPTimeout:  5 * time.Second,
	}, &http.Client{Transport: fn})
	if err != nil {
		t.Fatalf("NewGatewayClient() error: %v", err)
	}
	fetcher, err := NewNoteFetcherWithChapterCache(gateway, cache, 7*24*time.Hour, nil)
	if err != nil {
		t.Fatalf("NewNoteFetcherWithChapterCache() error: %v", err)
	}
	return fetcher
}

type stubChapterCache struct {
	data      map[string][]domainnote.ExternalBookChapter
	saveCount int
}

func (c *stubChapterCache) GetChapters(_ context.Context, sourceBookID string) ([]domainnote.ExternalBookChapter, bool, error) {
	chapters, ok := c.data[sourceBookID]
	if !ok || len(chapters) == 0 {
		return nil, false, nil
	}
	return append([]domainnote.ExternalBookChapter(nil), chapters...), true, nil
}

func (c *stubChapterCache) SaveChapters(_ context.Context, sourceBookID string, chapters []domainnote.ExternalBookChapter, _ time.Duration) error {
	if c.data == nil {
		c.data = make(map[string][]domainnote.ExternalBookChapter)
	}
	c.data[sourceBookID] = append([]domainnote.ExternalBookChapter(nil), chapters...)
	c.saveCount++
	return nil
}

func jsonResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func TestNoteFetcher_FetchBookNotesSuccess(t *testing.T) {
	fetcher := newTestNoteFetcher(t, func(r *http.Request) (*http.Response, error) {
		var req map[string]any
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode gateway req error: %v", err)
		}
		switch req["api_name"] {
		case bookBookmarkListAPIName:
			return jsonResponse(http.StatusOK, `{
				"chapters": [
					{"chapterUid": 10, "chapterIdx": 1, "title": "第一章 分税制"}
				],
				"updated": [
					{"bookmarkId": "bm_1", "chapterUid": 10, "markText": "财权上移，事权下移。", "range": "10-20", "createTime": 1700000000}
				]
			}`), nil
		case bookChapterInfoAPIName:
			return jsonResponse(http.StatusOK, `{
				"chapters": [
					{"chapterUid": 10, "chapterIdx": 1, "title": "第一章 分税制", "level": 1},
					{"chapterUid": 11, "chapterIdx": 2, "title": "第二章 土地财政", "level": 1}
				]
			}`), nil
		case reviewListAPIName:
			if req["bookid"] != "3300243951" {
				t.Fatalf("expected /review/list/mine lowercase bookid, got %+v", req)
			}
			if req["synckey"] == float64(1700000200) {
				return jsonResponse(http.StatusOK, `{
					"hasMore": 0,
					"synckey": 1700000300,
					"reviews": [
						{
							"review": {
								"reviewId": "rv_2",
								"chapterUid": 11,
								"chapterIdx": 2,
								"chapterName": "第二章 土地财政",
								"content": "第二页的个人想法",
								"createTime": 1700000250
							}
						}
					]
				}`), nil
			}
			return jsonResponse(http.StatusOK, `{
				"hasMore": 1,
				"synckey": 1700000200,
				"reviews": [
					{
						"reviewId": "rv_1",
						"review": {
							"reviewId": "rv_1",
							"chapterUid": 10,
							"abstract": "财权上移，事权下移。",
							"content": "这是地方政府寻找土地财政的制度动因。",
							"range": "10-20",
							"createTime": 1700000100
						}
					}
				]
			}`), nil
		default:
			return jsonResponse(http.StatusBadRequest, `{"errcode":-1}`), nil
		}
	})

	notes, err := fetcher.FetchBookNotes(context.Background(), "wrk-valid-key-123456", "3300243951")
	if err != nil {
		t.Fatalf("FetchBookNotes() error = %v", err)
	}
	if len(notes) != 3 {
		t.Fatalf("len(notes) = %d, want 3", len(notes))
	}
	if notes[0].SourceRefID != "bookmark:bm_1" || notes[0].ChapterRef != "weread:10" || notes[0].ChapterTitle != "第一章 分税制" || notes[0].HeadingRef != "" {
		t.Fatalf("unexpected highlight note: %+v", notes[0])
	}
	if notes[1].SourceRefID != "review:rv_1" || notes[1].Kind != domainnote.ExternalNoteKindThought || notes[1].ThoughtText == "" {
		t.Fatalf("unexpected thought note: %+v", notes[1])
	}
	if notes[2].SourceRefID != "review:rv_2" || notes[2].ChapterOrder != 2 || notes[2].ChapterTitle != "第二章 土地财政" {
		t.Fatalf("unexpected second page thought note: %+v", notes[2])
	}
}

func TestNoteFetcher_HierarchyMappingAndChapterCache(t *testing.T) {
	var chapterInfoCalls atomic.Int32
	cache := &stubChapterCache{}
	fetcher := newTestNoteFetcherWithCache(t, func(r *http.Request) (*http.Response, error) {
		var req map[string]any
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode gateway req error: %v", err)
		}
		switch req["api_name"] {
		case bookBookmarkListAPIName:
			return jsonResponse(http.StatusOK, `{
				"chapters": [
					{"chapterUid": 102, "chapterIdx": 3, "title": "1.1.1 税收分成"}
				],
				"updated": [
					{"bookmarkId": "bm_l3", "chapterUid": 102, "markText": "三级子节划线", "range": "10-20", "createTime": 1700000000},
					{"bookmarkId": "bm_l2", "chapterUid": 101, "markText": "二级小节划线", "range": "21-30", "createTime": 1700000010}
				]
			}`), nil
		case reviewListAPIName:
			return jsonResponse(http.StatusOK, `{
				"hasMore": 0,
				"reviews": [
					{
						"review": {
							"reviewId": "rv_l1",
							"chapterUid": 100,
							"content": "一级章节章顶想法",
							"createTime": 1700000020
						}
					}
				]
			}`), nil
		case bookChapterInfoAPIName:
			chapterInfoCalls.Add(1)
			return jsonResponse(http.StatusOK, `{
				"chapters": [
					{"chapterUid": 100, "chapterIdx": 1, "title": "第一章 分税制", "level": 1},
					{"chapterUid": 101, "chapterIdx": 2, "title": "1.1 央地财政", "level": 2},
					{"chapterUid": 102, "chapterIdx": 3, "title": "1.1.1 税收分成", "level": 3}
				]
			}`), nil
		default:
			return jsonResponse(http.StatusBadRequest, `{"errcode":-1}`), nil
		}
	}, cache)

	// 第一次调用：未命中缓存，应调用 1 次 /book/chapterinfo 并写入缓存。
	notes, err := fetcher.FetchBookNotes(context.Background(), "wrk-valid-key-123456", "3300243951")
	if err != nil {
		t.Fatalf("first FetchBookNotes() error = %v", err)
	}
	if chapterInfoCalls.Load() != 1 || cache.saveCount != 1 {
		t.Fatalf("expected 1 chapterinfo call and 1 cache save, got calls=%d saves=%d", chapterInfoCalls.Load(), cache.saveCount)
	}
	if len(notes) != 3 {
		t.Fatalf("len(notes) = %d, want 3", len(notes))
	}

	// 三级章节 102：归并到一级目录 100 + 二级小节 101，MergeChapterRef 与 Location 保留原始 102。
	if n := notes[0]; n.ChapterRef != "weread:100" || n.ChapterTitle != "第一章 分税制" ||
		n.HeadingRef != "weread:101" || n.HeadingTitle != "1.1 央地财政" || n.HeadingOrder != 2 ||
		n.MergeChapterRef != "weread:102" || n.Location != "1.1.1 税收分成" {
		t.Fatalf("unexpected L3 mapped note: %+v", n)
	}
	// 二级章节 101：归并到一级目录 100 + 二级小节 101。
	if n := notes[1]; n.ChapterRef != "weread:100" || n.HeadingRef != "weread:101" || n.HeadingTitle != "1.1 央地财政" || n.MergeChapterRef != "weread:101" {
		t.Fatalf("unexpected L2 mapped note: %+v", n)
	}
	// 一级章节 100：归并到一级目录 100，无小节。
	if n := notes[2]; n.ChapterRef != "weread:100" || n.HeadingRef != "" || n.HeadingTitle != "" {
		t.Fatalf("unexpected L1 mapped note: %+v", n)
	}

	// 第二次调用：应命中缓存，不再请求 /book/chapterinfo。
	if _, err := fetcher.FetchBookNotes(context.Background(), "wrk-valid-key-123456", "3300243951"); err != nil {
		t.Fatalf("second FetchBookNotes() error = %v", err)
	}
	if chapterInfoCalls.Load() != 1 {
		t.Fatalf("expected cache hit with no extra chapterinfo call, got calls=%d", chapterInfoCalls.Load())
	}
}

func TestNoteFetcher_ChapterCacheRefreshOnNewChapter(t *testing.T) {
	var chapterInfoCalls atomic.Int32
	cache := &stubChapterCache{
		data: map[string][]domainnote.ExternalBookChapter{
			"3300243951": {
				{ChapterID: "100", Order: 1, Title: "第一章", Level: 1},
			},
		},
	}
	fetcher := newTestNoteFetcherWithCache(t, func(r *http.Request) (*http.Response, error) {
		var req map[string]any
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode gateway req error: %v", err)
		}
		switch req["api_name"] {
		case bookBookmarkListAPIName:
			return jsonResponse(http.StatusOK, `{
				"updated": [
					{"bookmarkId": "bm_new", "chapterUid": 105, "markText": "新连载章节划线", "range": "1-10", "createTime": 1700000000}
				]
			}`), nil
		case reviewListAPIName:
			return jsonResponse(http.StatusOK, `{"hasMore": 0, "reviews": []}`), nil
		case bookChapterInfoAPIName:
			chapterInfoCalls.Add(1)
			return jsonResponse(http.StatusOK, `{
				"chapters": [
					{"chapterUid": 100, "chapterIdx": 1, "title": "第一章", "level": 1},
					{"chapterUid": 105, "chapterIdx": 2, "title": "第一节 新增", "level": 2}
				]
			}`), nil
		default:
			return jsonResponse(http.StatusBadRequest, `{"errcode":-1}`), nil
		}
	}, cache)

	notes, err := fetcher.FetchBookNotes(context.Background(), "wrk-valid-key-123456", "3300243951")
	if err != nil {
		t.Fatalf("FetchBookNotes() error = %v", err)
	}
	if chapterInfoCalls.Load() != 1 || cache.saveCount != 1 {
		t.Fatalf("expected 1 refresh chapterinfo call and 1 cache update, got calls=%d saves=%d", chapterInfoCalls.Load(), cache.saveCount)
	}
	if len(notes) != 1 || notes[0].ChapterRef != "weread:100" || notes[0].HeadingRef != "weread:105" || notes[0].HeadingTitle != "第一节 新增" {
		t.Fatalf("unexpected refreshed note: %+v", notes)
	}
}

func TestNoteFetcher_HierarchyEdgeCasesAndFallback(t *testing.T) {
	// 1. 前置无一级父节点的子章节、空标题一级占位节点、L1->L3 跳级章节。
	hierarchy := buildChapterHierarchy([]domainnote.ExternalBookChapter{
		{ChapterID: "1", Order: 1, Title: "序言子节", Level: 2},
		{ChapterID: "2", Order: 2, Title: "   ", Level: 1},
		{ChapterID: "3", Order: 3, Title: "第一章 正文", Level: 1},
		{ChapterID: "4", Order: 4, Title: "跳级三级节", Level: 3},
	})
	if target := hierarchy["1"]; target.FolderUID != "1" || target.FolderTitle != "序言子节" || target.HeadingUID != "" {
		t.Fatalf("unexpected leading L2 chapter target: %+v", target)
	}
	if _, exists := hierarchy["2"]; exists {
		t.Fatalf("empty title chapter should be skipped, got %+v", hierarchy["2"])
	}
	if target := hierarchy["4"]; target.FolderUID != "3" || target.FolderTitle != "第一章 正文" || target.HeadingUID != "" || target.RawTitle != "跳级三级节" {
		t.Fatalf("unexpected skipped-level L3 chapter target: %+v", target)
	}

	// 2. /book/chapterinfo 失败时降级使用 bookmarklist 原始章节，不阻断同步。
	fetcher := newTestNoteFetcher(t, func(r *http.Request) (*http.Response, error) {
		var req map[string]any
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode gateway req error: %v", err)
		}
		switch req["api_name"] {
		case bookBookmarkListAPIName:
			return jsonResponse(http.StatusOK, `{
				"chapters": [{"chapterUid": 50, "chapterIdx": 5, "title": "第五节 降级章节"}],
				"updated": [{"bookmarkId": "bm_fb", "chapterUid": 50, "markText": "降级划线", "range": "1-8", "createTime": 1700000000}]
			}`), nil
		case reviewListAPIName:
			return jsonResponse(http.StatusOK, `{"hasMore": 0, "reviews": []}`), nil
		case bookChapterInfoAPIName:
			return jsonResponse(http.StatusInternalServerError, `{"errcode":-1,"errmsg":"upstream down"}`), nil
		default:
			return jsonResponse(http.StatusBadRequest, `{"errcode":-1}`), nil
		}
	})

	notes, err := fetcher.FetchBookNotes(context.Background(), "wrk-valid-key-123456", "3300243951")
	if err != nil {
		t.Fatalf("FetchBookNotes() fallback error = %v", err)
	}
	if len(notes) != 1 || notes[0].ChapterRef != "weread:50" || notes[0].ChapterTitle != "第五节 降级章节" || notes[0].HeadingRef != "" {
		t.Fatalf("unexpected fallback note: %+v", notes)
	}
}

func TestNoteFetcher_CredentialRejected(t *testing.T) {
	fetcher := newTestNoteFetcher(t, func(r *http.Request) (*http.Response, error) {
		return jsonResponse(http.StatusOK, `{"errcode":-2012,"errmsg":"invalid token"}`), nil
	})

	_, err := fetcher.FetchBookNotes(context.Background(), "wrk-expired-key-123456", "3300243951")
	if !errors.Is(err, domainnote.ErrExternalNoteCredentialRejected) {
		t.Fatalf("FetchBookNotes() err = %v, want ErrExternalNoteCredentialRejected", err)
	}
}

func TestNoteFetcher_FetchLatestNoteTimesPagination(t *testing.T) {
	fetcher := newTestNoteFetcher(t, func(r *http.Request) (*http.Response, error) {
		var req map[string]any
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode gateway req error: %v", err)
		}
		if req["api_name"] != userNotebooksAPIName {
			t.Fatalf("unexpected api_name: %v", req["api_name"])
		}
		if req["lastSort"] == float64(1700000100) {
			return jsonResponse(http.StatusOK, `{
				"hasMore": 0,
				"books": [
					{"bookId": "b_page2", "noteCount": 0, "reviewCount": 2, "sort": 1700000050},
					{"bookId": "b_bookmark_only", "noteCount": 0, "reviewCount": 0, "sort": 1700000010}
				]
			}`), nil
		}
		return jsonResponse(http.StatusOK, `{
			"hasMore": 1,
			"books": [
				{"bookId": "b_page1", "noteCount": 3, "reviewCount": 1, "sort": 1700000100}
			]
		}`), nil
	})

	times, err := fetcher.FetchLatestNoteTimes(context.Background(), "wrk-valid-key-123456")
	if err != nil {
		t.Fatalf("FetchLatestNoteTimes() error = %v", err)
	}
	if len(times) != 2 || times["b_page1"].Unix() != 1700000100 || times["b_page2"].Unix() != 1700000050 {
		t.Fatalf("unexpected latest note times: %+v", times)
	}
	if _, exists := times["b_bookmark_only"]; exists {
		t.Fatalf("bookmark-only book should not appear in latest note times: %+v", times)
	}
}
