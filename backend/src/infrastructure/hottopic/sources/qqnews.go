package sources

import (
	"fmt"
	"net/http"
	"strings"

	domainhottopic "github.com/shanglihong/wasteland/backend/src/domain/hottopic"
	"github.com/shanglihong/wasteland/backend/src/utils"
)

const defaultQQNewsURL = "https://r.inews.qq.com/gw/event/hot_ranking_list?page_size=15"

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

// NewQQNewsFetcher 创建腾讯新闻热点精选信源抓取器。
func NewQQNewsFetcher(client *http.Client) domainhottopic.SourceFetcher {
	return newQQNewsFetcherWithURL(client, defaultQQNewsURL)
}

func newQQNewsFetcherWithURL(client *http.Client, endpoint string) domainhottopic.SourceFetcher {
	return newJSONFetcher(client, "qqnews", "腾讯新闻", domainhottopic.CategoryNews, endpoint,
		func(m *sourceMeta, payload qqNewsResponse) ([]domainhottopic.RawTopic, error) {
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
				targetURL := utils.FirstNonEmpty(normalizeHTTPURL(item.URL), normalizeHTTPURL(item.ShortURL))
				if id == "" || title == "" || targetURL == "" {
					continue
				}
				topics = append(topics, m.topic(
					id, title, targetURL,
					cleanSummary(item.Abstract), formatHeatValue(item.Comments, "讨论"),
					unixTimePtr(item.Timestamp),
				))
				if len(topics) >= maxFetchItems {
					break
				}
			}
			return topics, nil
		})
}
