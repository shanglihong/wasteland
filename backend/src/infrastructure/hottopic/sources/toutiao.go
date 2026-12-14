package sources

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	domainhottopic "github.com/shanglihong/wasteland/backend/src/domain/hottopic"
)

const defaultToutiaoURL = "https://www.toutiao.com/hot-event/hot-board/?origin=toutiao_pc"

var _ domainhottopic.SourceFetcher = (*toutiaoFetcher)(nil)

type toutiaoFetcher struct {
	client   *http.Client
	endpoint string
}

// NewToutiaoFetcher 创建今日头条热榜信源抓取器。
func NewToutiaoFetcher(client *http.Client) domainhottopic.SourceFetcher {
	return newToutiaoFetcherWithURL(client, defaultToutiaoURL)
}

func newToutiaoFetcherWithURL(client *http.Client, endpoint string) domainhottopic.SourceFetcher {
	return &toutiaoFetcher{client: client, endpoint: endpoint}
}

func (f *toutiaoFetcher) SourceKey() string                     { return "toutiao" }
func (f *toutiaoFetcher) SourceName() string                    { return "今日头条" }
func (f *toutiaoFetcher) CategoryID() domainhottopic.CategoryID { return domainhottopic.CategoryNews }

type toutiaoResponse struct {
	Data []struct {
		ClusterIDStr string `json:"ClusterIdStr"`
		Title        string `json:"Title"`
		URL          string `json:"Url"`
		HotValue     string `json:"HotValue"`
	} `json:"data"`
}

func (f *toutiaoFetcher) Fetch(ctx context.Context) ([]domainhottopic.RawTopic, error) {
	body, err := fetchURLBytes(ctx, f.client, f.endpoint)
	if err != nil {
		return nil, err
	}

	var payload toutiaoResponse
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("decode toutiao response: %w", err)
	}

	topics := make([]domainhottopic.RawTopic, 0, min(len(payload.Data), maxFetchItems))
	for _, item := range payload.Data {
		id := strings.TrimSpace(item.ClusterIDStr)
		title := strings.TrimSpace(item.Title)
		targetURL := normalizeHTTPURL(item.URL)
		if id == "" || title == "" || targetURL == "" {
			continue
		}

		topics = append(topics, domainhottopic.RawTopic{
			SourceKey:  f.SourceKey(),
			SourceName: f.SourceName(),
			CategoryID: f.CategoryID(),
			ExternalID: id,
			Title:      title,
			URL:        targetURL,
			HeatLabel:  formatHeatValue(parseInt64String(item.HotValue), "热度"),
		})
		if len(topics) >= maxFetchItems {
			break
		}
	}
	return topics, nil
}
