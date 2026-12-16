package sources

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"

	domainhottopic "github.com/shanglihong/wasteland/backend/src/domain/hottopic"
	"github.com/shanglihong/wasteland/backend/src/utils"
)

const defaultJuejinURL = "https://api.juejin.cn/content_api/v1/content/article_rank?category_id=1&type=hot"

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

// NewJuejinFetcher 创建稀土掘金热榜信源抓取器。
func NewJuejinFetcher(client *http.Client) domainhottopic.SourceFetcher {
	return newJuejinFetcherWithURL(client, defaultJuejinURL)
}

func newJuejinFetcherWithURL(client *http.Client, endpoint string) domainhottopic.SourceFetcher {
	return newJSONFetcher(client, "juejin", "稀土掘金", domainhottopic.CategoryDev, endpoint,
		func(m *sourceMeta, payload juejinResponse) ([]domainhottopic.RawTopic, error) {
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
				heat := utils.FirstNonEmpty(
					formatHeatValue(item.ContentCounter.HotRank, "热度"),
					formatHeatValue(item.ContentCounter.View, "阅读"),
				)
				topics = append(topics, m.topic(
					id, title, "https://juejin.cn/post/"+url.PathEscape(id),
					cleanSummary(item.Content.Brief), heat, nil,
				))
				if len(topics) >= maxFetchItems {
					break
				}
			}
			return topics, nil
		})
}
