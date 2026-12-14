package weread

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	domainreading "github.com/shanglihong/wasteland/backend/src/domain/reading"
)

type roundTripFunc func(req *http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return fn(req)
}

func newHandlerHTTPClient(handler http.Handler) *http.Client {
	return &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			resp := rec.Result()
			resp.Request = req
			return resp, nil
		}),
	}
}

func TestRankFetchers_QueryParamsHeadersAndFieldMapping(t *testing.T) {
	seenPaths := make(map[string]bool)
	longPara1 := strings.Repeat("悲惨世界长简介第一段内容", 15)
	longPara2 := strings.Repeat("悲惨世界长简介第二段内容", 10)
	longIntro := "  " + longPara1 + " \r\n\r\n  " + longPara2 + "\t补充说明  \r  "
	wantLongIntro := longPara1 + "\n" + longPara2 + " 补充说明"

	client := newHandlerHTTPClient(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("rank") != "1" {
			t.Errorf("expected query param rank=1 on %s, got %q", r.URL.Path, r.URL.RawQuery)
		}
		if r.Header.Get("User-Agent") == "" {
			t.Errorf("expected non-empty User-Agent header on %s", r.URL.Path)
		}
		if r.Header.Get("Referer") != defaultReferer {
			t.Errorf("expected Referer=%q, got %q", defaultReferer, r.Header.Get("Referer"))
		}
		seenPaths[r.URL.Path] = true

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"books": [
				{
					"bookInfo": {
						"bookId": " 3300157198 ",
						"title": " 悲惨世界 ",
						"author": " [法]维克多·雨果 ",
						"cover": "https://cdn.weread.qq.com/cover/1.jpg",
						"category": "文学-外国文学",
						"newRating": 946,
						"intro": "` + strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(longIntro, "\r", "\\r"), "\n", "\\n"), "\t", "\\t") + `",
						"readerLink": "https://weread.qq.com/web/reader/abc"
					}
				},
				{
					"bookInfo": {
						"bookId": "3300999999",
						"title": "无作者与兜底链接",
						"author": "   ",
						"cover": "ftp://invalid.example/cover.jpg",
						"category": "历史-",
						"newRating": 4,
						"intro": "  第一行  \n\n  第二行\t内容  \r\n   \r\n第三行   结尾",
						"readerLink": "javascript:alert(1)"
					}
				},
				{
					"bookInfo": {
						"bookId": "3300777777",
						"title": "满分支边界测试",
						"author": "测试者",
						"newRating": 1050,
						"readerLink": "https://weread.qq.com/web/reader/full"
					}
				},
				{
					"bookInfo": {
						"bookId": "",
						"title": "缺bookId应丢弃"
					}
				},
				{
					"bookInfo": {
						"bookId": "3300888888",
						"title": "   "
					}
				}
			]
		}`))
	}))

	fetchers := NewDefaultRankFetchers(client)
	if len(fetchers) != 3 {
		t.Fatalf("expected 3 default fetchers, got %d", len(fetchers))
	}

	wantOrder := []domainreading.RankCategoryID{
		domainreading.RankCategoryRising,
		domainreading.RankCategoryHotSearch,
		domainreading.RankCategoryNewBooks,
	}

	for i, f := range fetchers {
		if f.CategoryID() != wantOrder[i] {
			t.Fatalf("fetcher[%d].CategoryID() = %q, want %q", i, f.CategoryID(), wantOrder[i])
		}
		books, err := f.Fetch(context.Background())
		if err != nil {
			t.Fatalf("fetcher[%d] Fetch error: %v", i, err)
		}
		if len(books) != 3 {
			t.Fatalf("fetcher[%d] expected 3 valid books, got %d: %+v", i, len(books), books)
		}

		first := books[0]
		if first.BookID != "3300157198" || first.Title != "悲惨世界" || first.Author != "[法]维克多·雨果" {
			t.Fatalf("unexpected first book basic fields: %+v", first)
		}
		if first.Cover != "https://cdn.weread.qq.com/cover/1.jpg" {
			t.Fatalf("unexpected first book cover: %q", first.Cover)
		}
		if first.Genre != "外国文学" {
			t.Fatalf("unexpected first book genre: %q", first.Genre)
		}
		if first.RatingLabel != "推荐值 95%" {
			t.Fatalf("expected rounded rating '推荐值 95%%', got %q", first.RatingLabel)
		}
		if len([]rune(first.Summary)) <= 140 || strings.HasSuffix(first.Summary, "…") || first.Summary != wantLongIntro {
			t.Fatalf("expected full untruncated summary %q, got len=%d %q", wantLongIntro, len([]rune(first.Summary)), first.Summary)
		}
		if first.URL != "https://weread.qq.com/web/reader/abc" {
			t.Fatalf("unexpected first book url: %q", first.URL)
		}

		second := books[1]
		if second.Author != "" {
			t.Fatalf("expected empty author passed through without domain defaulting, got %q", second.Author)
		}
		if second.Cover != "" {
			t.Fatalf("expected invalid cover cleared, got %q", second.Cover)
		}
		if second.Genre != "历史" {
			t.Fatalf("expected trailing hyphen category trimmed to '历史', got %q", second.Genre)
		}
		if second.RatingLabel != "" {
			t.Fatalf("expected low rating rounding to 0%% cleared, got %q", second.RatingLabel)
		}
		wantSecondSummary := "第一行\n第二行 内容\n第三行 结尾"
		if second.Summary != wantSecondSummary {
			t.Fatalf("expected normalized paragraph summary %q, got %q", wantSecondSummary, second.Summary)
		}
		wantFallbackURL := "https://weread.qq.com/web/search/books?keyword=" + url.QueryEscape("无作者与兜底链接")
		if second.URL != wantFallbackURL {
			t.Fatalf("expected fallback search URL %q, got %q", wantFallbackURL, second.URL)
		}

		third := books[2]
		if third.RatingLabel != "推荐值 100%" {
			t.Fatalf("expected over-1000 rating clamped to '推荐值 100%%', got %q", third.RatingLabel)
		}
	}

	for _, expectedPath := range []string{
		"/web/bookListInCategory/rising",
		"/web/bookListInCategory/hot_search",
		"/web/bookListInCategory/newbook",
	} {
		if !seenPaths[expectedPath] {
			t.Errorf("expected request to path %q", expectedPath)
		}
	}
}

func TestRankFetcher_ErrorResponses(t *testing.T) {
	t.Run("non-200 status", func(t *testing.T) {
		client := newHandlerHTTPClient(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusBadGateway)
		}))

		f := newRankFetcher(client, domainreading.RankCategoryRising, defaultBaseURL+"/web/bookListInCategory/rising?rank=1")
		if _, err := f.Fetch(context.Background()); err == nil {
			t.Fatal("expected error for 502 status, got nil")
		}
	})

	t.Run("invalid json payload", func(t *testing.T) {
		client := newHandlerHTTPClient(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte("{broken json"))
		}))

		f := newRankFetcher(client, domainreading.RankCategoryRising, defaultBaseURL+"/web/bookListInCategory/rising?rank=1")
		if _, err := f.Fetch(context.Background()); err == nil {
			t.Fatal("expected error for broken json, got nil")
		}
	})
}
