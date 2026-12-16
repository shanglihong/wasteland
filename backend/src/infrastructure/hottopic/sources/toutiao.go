package sources

import (
	"net/http"
	"strings"

	domainhottopic "github.com/shanglihong/wasteland/backend/src/domain/hottopic"
)

const defaultToutiaoURL = "https://www.toutiao.com/hot-event/hot-board/?origin=toutiao_pc"

type toutiaoResponse struct {
	Data []struct {
		ClusterIDStr string `json:"ClusterIdStr"`
		Title        string `json:"Title"`
		URL          string `json:"Url"`
		HotValue     string `json:"HotValue"`
	} `json:"data"`
}

// NewToutiaoFetcher 创建今日头条热榜信源抓取器。
func NewToutiaoFetcher(client *http.Client) domainhottopic.SourceFetcher {
	return newToutiaoFetcherWithURL(client, defaultToutiaoURL)
}

func newToutiaoFetcherWithURL(client *http.Client, endpoint string) domainhottopic.SourceFetcher {
	return newJSONFetcher(client, "toutiao", "今日头条", domainhottopic.CategoryNews, endpoint,
		func(m *sourceMeta, payload toutiaoResponse) ([]domainhottopic.RawTopic, error) {
			topics := make([]domainhottopic.RawTopic, 0, min(len(payload.Data), maxFetchItems))
			for _, item := range payload.Data {
				id := strings.TrimSpace(item.ClusterIDStr)
				title := strings.TrimSpace(item.Title)
				targetURL := normalizeHTTPURL(item.URL)
				if id == "" || title == "" || targetURL == "" {
					continue
				}
				topics = append(topics, m.topic(
					id, title, targetURL, "",
					formatHeatValue(parseInt64String(item.HotValue), "热度"), nil,
				))
				if len(topics) >= maxFetchItems {
					break
				}
			}
			return topics, nil
		})
}
