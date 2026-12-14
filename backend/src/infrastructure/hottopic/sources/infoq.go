package sources

import (
	"net/http"
	"strings"

	domainhottopic "github.com/shanglihong/wasteland/backend/src/domain/hottopic"
)

const defaultInfoQURL = "https://www.infoq.cn/feed"

// NewInfoQFetcher 创建 InfoQ 中文 RSS 信源抓取器。
func NewInfoQFetcher(client *http.Client) domainhottopic.SourceFetcher {
	return newInfoQFetcherWithURL(client, defaultInfoQURL)
}

func newInfoQFetcherWithURL(client *http.Client, endpoint string) domainhottopic.SourceFetcher {
	return &rssFetcher{
		client:     client,
		sourceKey:  "infoq",
		sourceName: "InfoQ",
		categoryID: domainhottopic.CategoryDev,
		endpoint:   endpoint,
		summaryTransforms: []func(string) string{
			func(s string) string {
				s = strings.ReplaceAll(s, "点击查看原文>", "")
				return strings.ReplaceAll(s, "点击查看原文", "")
			},
		},
	}
}
