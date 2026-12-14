package weread

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"

	domainreading "github.com/shanglihong/wasteland/backend/src/domain/reading"
)

const (
	defaultBaseURL     = "https://weread.qq.com"
	defaultHTTPTimeout = 8 * time.Second
	defaultUserAgent   = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36"
	defaultReferer     = "https://weread.qq.com/"
	maxBodyBytes       = 4 << 20 // 4 MiB
)

var _ domainreading.RankSourceFetcher = (*rankFetcher)(nil)

// NewHTTPClient 创建用于微信读书公开接口抓取的标准 HTTP 客户端。
func NewHTTPClient(timeout time.Duration) *http.Client {
	if timeout <= 0 {
		timeout = defaultHTTPTimeout
	}
	return &http.Client{
		Timeout: timeout,
	}
}

// NewDefaultRankFetchers 按既定分类顺序返回微信读书飙升、热搜、新书三榜抓取器。
func NewDefaultRankFetchers(client *http.Client) []domainreading.RankSourceFetcher {
	return newRankFetchersWithBaseURL(client, defaultBaseURL)
}

func newRankFetchersWithBaseURL(client *http.Client, baseURL string) []domainreading.RankSourceFetcher {
	if client == nil {
		client = NewHTTPClient(defaultHTTPTimeout)
	}
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if base == "" {
		base = defaultBaseURL
	}
	return []domainreading.RankSourceFetcher{
		newRankFetcher(client, domainreading.RankCategoryRising, base+"/web/bookListInCategory/rising?rank=1"),
		newRankFetcher(client, domainreading.RankCategoryHotSearch, base+"/web/bookListInCategory/hot_search?rank=1"),
		newRankFetcher(client, domainreading.RankCategoryNewBooks, base+"/web/bookListInCategory/newbook?rank=1"),
	}
}

type rankFetcher struct {
	client     *http.Client
	categoryID domainreading.RankCategoryID
	endpoint   string
}

func newRankFetcher(client *http.Client, categoryID domainreading.RankCategoryID, endpoint string) *rankFetcher {
	return &rankFetcher{
		client:     client,
		categoryID: categoryID,
		endpoint:   endpoint,
	}
}

// CategoryID 返回本抓取器对应的阅读榜单分类标识。
func (f *rankFetcher) CategoryID() domainreading.RankCategoryID {
	return f.categoryID
}

type bookListResponse struct {
	Books []struct {
		BookInfo struct {
			BookID     string `json:"bookId"`
			Title      string `json:"title"`
			Author     string `json:"author"`
			Cover      string `json:"cover"`
			Category   string `json:"category"`
			NewRating  int    `json:"newRating"`
			Intro      string `json:"intro"`
			ReaderLink string `json:"readerLink"`
		} `json:"bookInfo"`
	} `json:"books"`
}

// Fetch 拉取微信读书单个分类榜单并清洗为领域标准 RawRankBook 列表。
func (f *rankFetcher) Fetch(ctx context.Context) ([]domainreading.RawRankBook, error) {
	if f == nil || f.client == nil {
		return nil, errors.New("weread http client must not be nil")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, f.endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("build weread request %q: %w", f.endpoint, err)
	}
	req.Header.Set("User-Agent", defaultUserAgent)
	req.Header.Set("Referer", defaultReferer)
	req.Header.Set("Accept", "application/json, text/plain, */*")

	resp, err := f.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request weread %q: %w", f.endpoint, err)
	}
	defer func() {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("weread %q returned unexpected status %d", f.endpoint, resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read weread response %q: %w", f.endpoint, err)
	}
	if int64(len(body)) > maxBodyBytes {
		return nil, fmt.Errorf("weread response from %q exceeds limit %d bytes", f.endpoint, maxBodyBytes)
	}

	var payload bookListResponse
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("decode weread response %q: %w", f.endpoint, err)
	}

	books := make([]domainreading.RawRankBook, 0, len(payload.Books))
	for _, entry := range payload.Books {
		info := entry.BookInfo
		bookID := strings.TrimSpace(info.BookID)
		title := strings.TrimSpace(info.Title)
		if bookID == "" || title == "" {
			continue
		}

		author := strings.TrimSpace(info.Author)

		targetURL := sanitizeHTTPURL(info.ReaderLink)
		if targetURL == "" {
			targetURL = "https://weread.qq.com/web/search/books?keyword=" + url.QueryEscape(title)
		}

		books = append(books, domainreading.RawRankBook{
			CategoryID:  f.categoryID,
			BookID:      bookID,
			Title:       title,
			Author:      author,
			Cover:       sanitizeHTTPURL(info.Cover),
			Genre:       extractLeafCategory(info.Category),
			RatingLabel: formatNewRating(info.NewRating),
			Summary:     cleanIntro(info.Intro),
			URL:         targetURL,
		})
	}
	return books, nil
}

func sanitizeHTTPURL(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.Host == "" {
		return ""
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return ""
	}
	return trimmed
}

func extractLeafCategory(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	parts := strings.Split(trimmed, "-")
	for i := len(parts) - 1; i >= 0; i-- {
		if seg := strings.TrimSpace(parts[i]); seg != "" {
			return seg
		}
	}
	return ""
}

func formatNewRating(rating int) string {
	if rating <= 0 {
		return ""
	}
	percent := int(math.Round(float64(rating) / 10.0))
	if percent <= 0 {
		return ""
	}
	if percent > 100 {
		percent = 100
	}
	return fmt.Sprintf("推荐值 %d%%", percent)
}

func cleanIntro(raw string) string {
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")

	lines := strings.Split(normalized, "\n")
	paragraphs := make([]string, 0, len(lines))
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		paragraphs = append(paragraphs, strings.Join(fields, " "))
	}
	return strings.Join(paragraphs, "\n")
}
