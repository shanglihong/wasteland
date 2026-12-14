package sources

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	domainhottopic "github.com/shanglihong/wasteland/backend/src/domain/hottopic"
)

const defaultJuejinURL = "https://api.juejin.cn/content_api/v1/content/article_rank?category_id=1&type=hot"

var _ domainhottopic.SourceFetcher = (*juejinFetcher)(nil)

type juejinFetcher struct {
	client   *http.Client
	endpoint string
}

// NewJuejinFetcher 创建稀土掘金热榜信源抓取器。
func NewJuejinFetcher(client *http.Client) domainhottopic.SourceFetcher {
	return newJuejinFetcherWithURL(client, defaultJuejinURL)
}

func newJuejinFetcherWithURL(client *http.Client, endpoint string) domainhottopic.SourceFetcher {
	return &juejinFetcher{client: client, endpoint: endpoint}
}

func (f *juejinFetcher) SourceKey() string                     { return "juejin" }
func (f *juejinFetcher) SourceName() string                    { return "稀土掘金" }
func (f *juejinFetcher) CategoryID() domainhottopic.CategoryID { return domainhottopic.CategoryTech }

type juejinResponse struct {
	ErrNo int `json:"err_no"`
	Data  []struct {
		Content struct {
			ContentID string `json:"content_id"`
			Title     string `json:"title"`
			Brief     string `json:"brief"`
		} `json:"content"`
		ContentCounter struct {
			HotRank int64 `json:"hot_rank"`
			View    int64 `json:"view"`
		} `json:"content_counter"`
	} `json:"data"`
}

func (f *juejinFetcher) Fetch(ctx context.Context) ([]domainhottopic.RawTopic, error) {
	body, err := fetchURLBytes(ctx, f.client, f.endpoint)
	if err != nil {
		return nil, err
	}

	var payload juejinResponse
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("decode juejin response: %w", err)
	}
	if payload.ErrNo != 0 {
		return nil, fmt.Errorf("juejin unexpected err_no %d", payload.ErrNo)
	}

	topics := make([]domainhottopic.RawTopic, 0, min(len(payload.Data), maxFetchItems))
	for _, item := range payload.Data {
		id := strings.TrimSpace(item.Content.ContentID)
		title := strings.TrimSpace(item.Content.Title)
		if id == "" || title == "" {
			continue
		}

		heat := formatHeatValue(item.ContentCounter.HotRank, "热度")
		if heat == "" {
			heat = formatHeatValue(item.ContentCounter.View, "阅读")
		}

		topics = append(topics, domainhottopic.RawTopic{
			SourceKey:  f.SourceKey(),
			SourceName: f.SourceName(),
			CategoryID: f.CategoryID(),
			ExternalID: id,
			Title:      title,
			URL:        "https://juejin.cn/post/" + url.PathEscape(id),
			Summary:    cleanSummary(item.Content.Brief),
			HeatLabel:  heat,
		})
		if len(topics) >= maxFetchItems {
			break
		}
	}
	return topics, nil
}
