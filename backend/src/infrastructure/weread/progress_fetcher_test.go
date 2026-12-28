package weread

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/shanglihong/wasteland/backend/src/common/config"
	domainbook "github.com/shanglihong/wasteland/backend/src/domain/reading/book"
)

func TestProgressFetcher_FetchShelfAndBookProgress(t *testing.T) {
	t.Parallel()

	const apiKey = "wrk-progress-valid-key-9988"

	client := newHandlerHTTPClient(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+apiKey {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"errmsg":"unauthorized"}`))
			return
		}
		var reqBody map[string]any
		if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
			t.Errorf("decode request body: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		switch reqBody["api_name"] {
		case shelfSyncAPIName:
			_, _ = w.Write([]byte(`{
				"books": [
					{
						"bookId": "1001",
						"title": "置身事内",
						"author": "兰小欢",
						"cover": "https://cdn.weread.qq.com/weread/cover/1001.jpg",
						"category": "经济理财-经济学",
						"readUpdateTime": 1765872000,
						"finishReading": 0,
						"secret": 0,
						"readerLink": "https://weread.qq.com/web/reader/1001"
					},
					{
						"bookId": "1002",
						"title": "私密书",
						"author": "佚名",
						"cover": "javascript:alert(1)",
						"category": "文学",
						"readUpdateTime": 1765872000000,
						"finishReading": 0,
						"secret": 1,
						"readerLink": ""
					},
					{
						"bookId": "1003",
						"title": "已读完的书",
						"author": "作者C",
						"readUpdateTime": 1765800000,
						"finishReading": 1,
						"secret": 0
					}
				],
				"albums": [{"albumInfo": {"bookId": "a1", "title": "有声书不应混入"}}]
			}`))
		case bookGetProgressAPIName:
			switch reqBody["bookId"] {
			case "1001":
				_, _ = w.Write([]byte(`{
					"bookId": "1001",
					"book": {
						"progress": 68,
						"updateTime": 1765875600,
						"recordReadingTime": 3600
					}
				}`))
			case "1002":
				_, _ = w.Write([]byte(`{"bookId": "1002", "errcode": 0}`))
			default:
				_, _ = w.Write([]byte(`{"errcode": -2013, "errmsg": "鉴权失败"}`))
			}
		default:
			w.WriteHeader(http.StatusBadRequest)
		}
	}))

	gateway, err := NewGatewayClient(config.WeReadConfig{
		GatewayURL:   testGatewayURL,
		SkillVersion: "1.0.6",
		HTTPTimeout:  2 * time.Second,
	}, client)
	if err != nil {
		t.Fatalf("NewGatewayClient() error: %v", err)
	}
	fetcher, err := NewProgressFetcher(gateway)
	if err != nil {
		t.Fatalf("NewProgressFetcher() error: %v", err)
	}

	books, err := fetcher.FetchShelfBooks(context.Background(), apiKey)
	if err != nil {
		t.Fatalf("FetchShelfBooks() error: %v", err)
	}
	if len(books) != 3 {
		t.Fatalf("FetchShelfBooks() len = %d, want 3", len(books))
	}
	if books[0].BookID != "1001" || books[0].Secret || books[0].FinishReading ||
		books[0].Cover != "https://cdn.weread.qq.com/weread/cover/1001.jpg" ||
		books[0].Genre != "经济学" ||
		books[0].URL != "https://weread.qq.com/web/reader/1001" {
		t.Fatalf("unexpected book[0]: %+v", books[0])
	}
	if !books[1].Secret || books[1].Cover != "" || books[1].Genre != "文学" ||
		!strings.HasPrefix(books[1].URL, "https://weread.qq.com/web/search/books?keyword=") ||
		books[1].ReadUpdateTime.Unix() != 1765872000 {
		t.Fatalf("unexpected book[1]: %+v", books[1])
	}
	if !books[2].FinishReading {
		t.Fatalf("expected book[2].FinishReading=true, got %+v", books[2])
	}

	prog, err := fetcher.FetchBookProgress(context.Background(), apiKey, "1001")
	if err != nil {
		t.Fatalf("FetchBookProgress(1001) error: %v", err)
	}
	if prog.Progress != 68 || prog.ReadingSeconds != 3600 || prog.UpdateTime.Unix() != 1765875600 {
		t.Fatalf("unexpected progress: %+v", prog)
	}

	unreadProg, err := fetcher.FetchBookProgress(context.Background(), apiKey, "1002")
	if err != nil || unreadProg.Progress != 0 {
		t.Fatalf("FetchBookProgress(1002) = (%+v, %v), want progress 0", unreadProg, err)
	}

	_, err = fetcher.FetchBookProgress(context.Background(), apiKey, "9999")
	if !errors.Is(err, domainbook.ErrProgressWeReadKeyRejected) {
		t.Fatalf("FetchBookProgress(rejected) error = %v, want ErrProgressWeReadKeyRejected", err)
	}
	if strings.Contains(err.Error(), apiKey) {
		t.Fatalf("error leaked api key: %q", err.Error())
	}
}

func TestProgressFetcher_FailClosedOnInvalidPayloads(t *testing.T) {
	t.Parallel()

	const apiKey = "wrk-progress-failclosed-1234"
	client := newHandlerHTTPClient(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":500,"msg":"proxy error"}`))
	}))

	gateway, _ := NewGatewayClient(config.WeReadConfig{
		GatewayURL:   testGatewayURL,
		SkillVersion: "1.0.6",
		HTTPTimeout:  time.Second,
	}, client)
	fetcher, _ := NewProgressFetcher(gateway)

	if _, err := fetcher.FetchShelfBooks(context.Background(), apiKey); !errors.Is(err, domainbook.ErrProgressUpstreamUnavailable) {
		t.Fatalf("FetchShelfBooks() error = %v, want ErrProgressUpstreamUnavailable", err)
	}
	if _, err := fetcher.FetchBookProgress(context.Background(), apiKey, "1001"); !errors.Is(err, domainbook.ErrProgressUpstreamUnavailable) {
		t.Fatalf("FetchBookProgress() error = %v, want ErrProgressUpstreamUnavailable", err)
	}
}
