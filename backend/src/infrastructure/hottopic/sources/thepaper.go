package sources

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	domainhottopic "github.com/shanglihong/wasteland/backend/src/domain/hottopic"
)

const defaultThePaperURL = "https://cache.thepaper.cn/contentapi/wwwIndex/rightSidebar"

var _ domainhottopic.SourceFetcher = (*thePaperFetcher)(nil)

type thePaperFetcher struct {
	client   *http.Client
	endpoint string
}

// NewThePaperFetcher 创建澎湃新闻热榜信源抓取器。
func NewThePaperFetcher(client *http.Client) domainhottopic.SourceFetcher {
	return newThePaperFetcherWithURL(client, defaultThePaperURL)
}

func newThePaperFetcherWithURL(client *http.Client, endpoint string) domainhottopic.SourceFetcher {
	return &thePaperFetcher{client: client, endpoint: endpoint}
}

func (f *thePaperFetcher) SourceKey() string                     { return "thepaper" }
func (f *thePaperFetcher) SourceName() string                    { return "澎湃新闻" }
func (f *thePaperFetcher) CategoryID() domainhottopic.CategoryID { return domainhottopic.CategoryNews }

type thePaperResponse struct {
	ResultCode int `json:"resultCode"`
	Data       struct {
		HotNews []struct {
			ContID         string `json:"contId"`
			Name           string `json:"name"`
			InteractionNum string `json:"interactionNum"`
			PraiseTimes    string `json:"praiseTimes"`
			PubTimeLong    int64  `json:"pubTimeLong"`
		} `json:"hotNews"`
	} `json:"data"`
}

func (f *thePaperFetcher) Fetch(ctx context.Context) ([]domainhottopic.RawTopic, error) {
	body, err := fetchURLBytes(ctx, f.client, f.endpoint)
	if err != nil {
		return nil, err
	}

	var payload thePaperResponse
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("decode thepaper response: %w", err)
	}
	if payload.ResultCode != 1 {
		return nil, fmt.Errorf("thepaper unexpected resultCode %d", payload.ResultCode)
	}

	topics := make([]domainhottopic.RawTopic, 0, min(len(payload.Data.HotNews), maxFetchItems))
	for _, item := range payload.Data.HotNews {
		contID := strings.TrimSpace(item.ContID)
		title := strings.TrimSpace(item.Name)
		if contID == "" || title == "" {
			continue
		}

		var pub *time.Time
		if item.PubTimeLong > 0 {
			t := time.UnixMilli(item.PubTimeLong).UTC()
			pub = &t
		}

		heat := formatHeatValue(parseInt64String(item.InteractionNum), "互动")
		if heat == "" {
			heat = formatHeatValue(parseInt64String(item.PraiseTimes), "赞")
		}

		topics = append(topics, domainhottopic.RawTopic{
			SourceKey:   f.SourceKey(),
			SourceName:  f.SourceName(),
			CategoryID:  f.CategoryID(),
			ExternalID:  contID,
			Title:       title,
			URL:         "https://www.thepaper.cn/newsDetail_forward_" + url.PathEscape(contID),
			HeatLabel:   heat,
			PublishedAt: pub,
		})
		if len(topics) >= maxFetchItems {
			break
		}
	}
	return topics, nil
}
