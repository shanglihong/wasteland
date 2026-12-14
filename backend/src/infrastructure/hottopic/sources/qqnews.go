package sources

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	domainhottopic "github.com/shanglihong/wasteland/backend/src/domain/hottopic"
)

const defaultQQNewsURL = "https://r.inews.qq.com/gw/event/hot_ranking_list?page_size=15"

var _ domainhottopic.SourceFetcher = (*qqNewsFetcher)(nil)

type qqNewsFetcher struct {
	client   *http.Client
	endpoint string
}

// NewQQNewsFetcher 创建腾讯新闻热点精选信源抓取器。
func NewQQNewsFetcher(client *http.Client) domainhottopic.SourceFetcher {
	return newQQNewsFetcherWithURL(client, defaultQQNewsURL)
}

func newQQNewsFetcherWithURL(client *http.Client, endpoint string) domainhottopic.SourceFetcher {
	return &qqNewsFetcher{client: client, endpoint: endpoint}
}

func (f *qqNewsFetcher) SourceKey() string                     { return "qqnews" }
func (f *qqNewsFetcher) SourceName() string                    { return "腾讯新闻" }
func (f *qqNewsFetcher) CategoryID() domainhottopic.CategoryID { return domainhottopic.CategoryNews }

type qqNewsResponse struct {
	Ret    int `json:"ret"`
	IDList []struct {
		NewsList []struct {
			ID          string `json:"id"`
			ArticleType string `json:"articletype"`
			Title       string `json:"title"`
			URL         string `json:"url"`
			ShortURL    string `json:"surl"`
			Abstract    string `json:"abstract"`
			Comments    int64  `json:"comments"`
			Timestamp   int64  `json:"timestamp"`
		} `json:"newslist"`
	} `json:"idlist"`
}

func (f *qqNewsFetcher) Fetch(ctx context.Context) ([]domainhottopic.RawTopic, error) {
	body, err := fetchURLBytes(ctx, f.client, f.endpoint)
	if err != nil {
		return nil, err
	}

	var payload qqNewsResponse
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("decode qqnews response: %w", err)
	}
	if payload.Ret != 0 {
		return nil, fmt.Errorf("qqnews unexpected ret %d", payload.Ret)
	}
	if len(payload.IDList) == 0 {
		return nil, nil
	}

	rawList := payload.IDList[0].NewsList
	topics := make([]domainhottopic.RawTopic, 0, min(len(rawList), maxFetchItems))
	for _, item := range rawList {
		// 过滤榜单顶部说明条目（articletype == "560" 或无正文 URL）
		if strings.TrimSpace(item.ArticleType) == "560" {
			continue
		}
		id := strings.TrimSpace(item.ID)
		title := strings.TrimSpace(item.Title)
		targetURL := normalizeHTTPURL(item.URL)
		if targetURL == "" {
			targetURL = normalizeHTTPURL(item.ShortURL)
		}
		if id == "" || title == "" || targetURL == "" {
			continue
		}

		var pub *time.Time
		if item.Timestamp > 0 {
			t := time.Unix(item.Timestamp, 0).UTC()
			pub = &t
		}

		topics = append(topics, domainhottopic.RawTopic{
			SourceKey:   f.SourceKey(),
			SourceName:  f.SourceName(),
			CategoryID:  f.CategoryID(),
			ExternalID:  id,
			Title:       title,
			URL:         targetURL,
			Summary:     cleanSummary(item.Abstract),
			HeatLabel:   formatHeatValue(item.Comments, "讨论"),
			PublishedAt: pub,
		})
		if len(topics) >= maxFetchItems {
			break
		}
	}
	return topics, nil
}
