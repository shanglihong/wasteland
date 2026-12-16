package sources

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	domainhottopic "github.com/shanglihong/wasteland/backend/src/domain/hottopic"
	"github.com/shanglihong/wasteland/backend/src/utils"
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

// sourceMeta 封装单个热点信源的公共元数据与 RawTopic 构造能力。
type sourceMeta struct {
	client     *http.Client
	sourceKey  string
	sourceName string
	categoryID domainhottopic.CategoryID
	endpoint   string
}

func (m *sourceMeta) SourceKey() string                     { return m.sourceKey }
func (m *sourceMeta) SourceName() string                    { return m.sourceName }
func (m *sourceMeta) CategoryID() domainhottopic.CategoryID { return m.categoryID }

func (m *sourceMeta) topic(extID, title, targetURL, summary, heat string, pub *time.Time) domainhottopic.RawTopic {
	return domainhottopic.RawTopic{
		SourceKey:   m.sourceKey,
		SourceName:  m.sourceName,
		CategoryID:  m.categoryID,
		ExternalID:  extID,
		Title:       title,
		URL:         targetURL,
		Summary:     summary,
		HeatLabel:   heat,
		PublishedAt: pub,
	}
}

// jsonFetcher 通用 JSON 信源抓取适配器，统一拉取、解码与条目上限控制。
type jsonFetcher[Resp any] struct {
	sourceMeta
	parse func(m *sourceMeta, payload Resp) ([]domainhottopic.RawTopic, error)
}

func newJSONFetcher[Resp any](
	client *http.Client,
	sourceKey, sourceName string,
	categoryID domainhottopic.CategoryID,
	endpoint string,
	parse func(m *sourceMeta, payload Resp) ([]domainhottopic.RawTopic, error),
) domainhottopic.SourceFetcher {
	return &jsonFetcher[Resp]{
		sourceMeta: sourceMeta{client: client, sourceKey: sourceKey, sourceName: sourceName, categoryID: categoryID, endpoint: endpoint},
		parse:      parse,
	}
}

func (f *jsonFetcher[Resp]) Fetch(ctx context.Context) ([]domainhottopic.RawTopic, error) {
	body, err := fetchURLBytes(ctx, f.client, f.endpoint)
	if err != nil {
		return nil, err
	}
	var payload Resp
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("decode %s response: %w", f.sourceKey, err)
	}
	topics, err := f.parse(&f.sourceMeta, payload)
	if err != nil {
		return nil, err
	}
	if len(topics) > maxFetchItems {
		return topics[:maxFetchItems], nil
	}
	return topics, nil
}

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
	if resp.StatusCode != http.StatusOK {
		utils.DrainAndClose(resp.Body)
		return nil, fmt.Errorf("request %q returned unexpected status %d", targetURL, resp.StatusCode)
	}
	body, err := utils.ReadLimitedBody(resp.Body, maxBodyBytes)
	if err != nil {
		return nil, fmt.Errorf("read response %q: %w", targetURL, err)
	}
	return body, nil
}

// cleanSummary 去除 HTML 标签、反转义实体、执行可选站点清洗转换、折叠空白并按 rune 长度截断。
func cleanSummary(raw string, transforms ...func(string) string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	stripped := htmlTagPattern.ReplaceAllString(html.UnescapeString(trimmed), " ")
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

func unixTimePtr(raw int64) *time.Time {
	parsed := utils.ParseUnixTimestampUTC(raw)
	if parsed.IsZero() {
		return nil
	}
	return &parsed
}

// normalizeHTTPURL 校验并规范化外部条目链接，自动补全协议相对地址，拒绝非 http/https 协议。
func normalizeHTTPURL(raw string) string {
	return utils.SanitizeHTTPURL(raw, true)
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
	sourceMeta
	summaryTransforms []func(string) string
}

func newRSSFetcher(
	client *http.Client,
	sourceKey, sourceName string,
	categoryID domainhottopic.CategoryID,
	endpoint string,
	transforms ...func(string) string,
) domainhottopic.SourceFetcher {
	return &rssFetcher{
		sourceMeta:        sourceMeta{client: client, sourceKey: sourceKey, sourceName: sourceName, categoryID: categoryID, endpoint: endpoint},
		summaryTransforms: transforms,
	}
}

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
		extSource := utils.FirstNonEmpty(item.GUID, link)
		topics = append(topics, f.topic(
			shortHashID(extSource), title, link,
			cleanSummary(item.Description, f.summaryTransforms...), "",
			parseRSSPubDate(item.PubDate),
		))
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
