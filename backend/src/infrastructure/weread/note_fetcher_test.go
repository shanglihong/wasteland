package weread

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/shanglihong/wasteland/backend/src/common/config"
	domainnote "github.com/shanglihong/wasteland/backend/src/domain/reading/note"
)

func newTestNoteFetcher(t *testing.T, fn roundTripFunc) *NoteFetcher {
	t.Helper()
	gateway, err := NewGatewayClient(config.WeReadConfig{
		GatewayURL:   "https://i.weread.qq.com/api/agent/gateway",
		SkillVersion: "1.0.7",
		HTTPTimeout:  5 * time.Second,
	}, &http.Client{Transport: fn})
	if err != nil {
		t.Fatalf("NewGatewayClient() error: %v", err)
	}
	fetcher, err := NewNoteFetcher(gateway)
	if err != nil {
		t.Fatalf("NewNoteFetcher() error: %v", err)
	}
	return fetcher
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
					{"chapterUid": 10, "chapterIdx": 1, "title": "第一章 分税制"},
					{"chapterUid": 11, "chapterIdx": 2, "title": "第二章 土地财政"}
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
	if notes[0].SourceRefID != "bookmark:bm_1" || notes[0].ChapterRef != "weread:10" || notes[0].ChapterTitle != "第一章 分税制" {
		t.Fatalf("unexpected highlight note: %+v", notes[0])
	}
	if notes[1].SourceRefID != "review:rv_1" || notes[1].Kind != domainnote.ExternalNoteKindThought || notes[1].ThoughtText == "" {
		t.Fatalf("unexpected thought note: %+v", notes[1])
	}
	if notes[2].SourceRefID != "review:rv_2" || notes[2].ChapterOrder != 2 || notes[2].ChapterTitle != "第二章 土地财政" {
		t.Fatalf("unexpected second page thought note: %+v", notes[2])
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
