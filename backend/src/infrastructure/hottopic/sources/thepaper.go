package sources

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"

	domainhottopic "github.com/shanglihong/wasteland/backend/src/domain/hottopic"
	"github.com/shanglihong/wasteland/backend/src/utils"
)

const defaultThePaperURL = "https://cache.thepaper.cn/contentapi/wwwIndex/rightSidebar"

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

// NewThePaperFetcher 创建澎湃新闻热榜信源抓取器。
func NewThePaperFetcher(client *http.Client) domainhottopic.SourceFetcher {
	return newThePaperFetcherWithURL(client, defaultThePaperURL)
}

func newThePaperFetcherWithURL(client *http.Client, endpoint string) domainhottopic.SourceFetcher {
	return newJSONFetcher(client, "thepaper", "澎湃新闻", domainhottopic.CategoryNews, endpoint,
		func(m *sourceMeta, payload thePaperResponse) ([]domainhottopic.RawTopic, error) {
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
				heat := utils.FirstNonEmpty(
					formatHeatValue(parseInt64String(item.InteractionNum), "互动"),
					formatHeatValue(parseInt64String(item.PraiseTimes), "赞"),
				)
				topics = append(topics, m.topic(
					contID, title, "https://www.thepaper.cn/newsDetail_forward_"+url.PathEscape(contID),
					"", heat, unixTimePtr(item.PubTimeLong),
				))
				if len(topics) >= maxFetchItems {
					break
				}
			}
			return topics, nil
		})
}
