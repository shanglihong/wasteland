package sources

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	domainhottopic "github.com/shanglihong/wasteland/backend/src/domain/hottopic"
)

const (
	defaultUserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36"
	maxBodyBytes     = 2 << 20 // 2 MiB
	maxSummaryRunes  = 140
	maxFetchItems    = 15
)

var (
	htmlTagPattern    = regexp.MustCompile(`<[^>]*>`)
	whitespacePattern = regexp.MustCompile(`\s+`)
)

func fetchURLBytes(ctx context.Context, client *http.Client, targetURL string) ([]byte, error) {
	if client == nil {
		return nil, errors.New("http client must not be nil")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return nil, fmt.Errorf("build request %q: %w", targetURL, err)
	}
	req.Header.Set("User-Agent", defaultUserAgent)
	req.Header.Set("Accept", "application/json, application/xml, text/xml, */*")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request %q: %w", targetURL, err)
	}
	defer func() {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("request %q returned unexpected status %d", targetURL, resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read response %q: %w", targetURL, err)
	}
	if int64(len(body)) > maxBodyBytes {
		return nil, fmt.Errorf("response from %q exceeds limit %d bytes", targetURL, maxBodyBytes)
	}
	return body, nil
}

// cleanSummary 去除 HTML 标签、反转义实体、执行可选站点清洗转换、折叠空白并按 rune 长度截断。
func cleanSummary(raw string, transforms ...func(string) string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	unescaped := html.UnescapeString(trimmed)
	stripped := htmlTagPattern.ReplaceAllString(unescaped, " ")
	stripped = html.UnescapeString(stripped)
	for _, fn := range transforms {
		if fn != nil {
			stripped = fn(stripped)
		}
	}
	normalized := strings.TrimSpace(whitespacePattern.ReplaceAllString(stripped, " "))
	if normalized == "" {
		return ""
	}
	runes := []rune(normalized)
	if len(runes) <= maxSummaryRunes {
		return normalized
	}
	return strings.TrimSpace(string(runes[:maxSummaryRunes-1])) + "…"
}

func formatHeatValue(value int64, suffix string) string {
	if value <= 0 {
		return ""
	}
	if value >= 10000 {
		return fmt.Sprintf("%.1f 万%s", float64(value)/10000.0, suffix)
	}
	return fmt.Sprintf("%d %s", value, suffix)
}

func parseInt64String(raw string) int64 {
	n, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil {
		return 0
	}
	return n
}

func shortHashID(raw string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(raw)))
	return hex.EncodeToString(sum[:8])
}

// normalizeHTTPURL 校验并规范化外部条目链接，自动补全协议相对地址，拒绝非 http/https 协议。
func normalizeHTTPURL(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	if strings.HasPrefix(trimmed, "//") {
		trimmed = "https:" + trimmed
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

type rssDocument struct {
	Channel struct {
		Items []rssItem `xml:"item"`
	} `xml:"channel"`
}

type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	GUID        string `xml:"guid"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

var _ domainhottopic.SourceFetcher = (*rssFetcher)(nil)

// rssFetcher 通用 RSS 2.0 抓取适配器，供标准 RSS 信源复用。
type rssFetcher struct {
	client            *http.Client
	sourceKey         string
	sourceName        string
	categoryID        domainhottopic.CategoryID
	endpoint          string
	summaryTransforms []func(string) string
}

func (f *rssFetcher) SourceKey() string                     { return f.sourceKey }
func (f *rssFetcher) SourceName() string                    { return f.sourceName }
func (f *rssFetcher) CategoryID() domainhottopic.CategoryID { return f.categoryID }

func (f *rssFetcher) Fetch(ctx context.Context) ([]domainhottopic.RawTopic, error) {
	body, err := fetchURLBytes(ctx, f.client, f.endpoint)
	if err != nil {
		return nil, err
	}

	var doc rssDocument
	if err := xml.Unmarshal(body, &doc); err != nil {
		return nil, fmt.Errorf("parse rss xml from %q: %w", f.sourceKey, err)
	}

	topics := make([]domainhottopic.RawTopic, 0, min(len(doc.Channel.Items), maxFetchItems))
	for _, item := range doc.Channel.Items {
		title := strings.TrimSpace(html.UnescapeString(item.Title))
		link := normalizeHTTPURL(item.Link)
		if title == "" || link == "" {
			continue
		}

		extSource := strings.TrimSpace(item.GUID)
		if extSource == "" {
			extSource = link
		}

		topics = append(topics, domainhottopic.RawTopic{
			SourceKey:   f.sourceKey,
			SourceName:  f.sourceName,
			CategoryID:  f.categoryID,
			ExternalID:  shortHashID(extSource),
			Title:       title,
			URL:         link,
			Summary:     cleanSummary(item.Description, f.summaryTransforms...),
			PublishedAt: parseRSSPubDate(item.PubDate),
		})
		if len(topics) >= maxFetchItems {
			break
		}
	}
	return topics, nil
}

func parseRSSPubDate(raw string) *time.Time {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	layouts := []string{
		time.RFC1123Z,
		time.RFC1123,
		time.RFC3339,
		"Mon, 2 Jan 2006 15:04:05 -0700",
		"Mon, 2 Jan 2006 15:04:05 MST",
		"2006-01-02 15:04:05",
	}
	for _, layout := range layouts {
		if parsed, err := time.Parse(layout, trimmed); err == nil {
			utc := parsed.UTC()
			return &utc
		}
	}
	return nil
}
