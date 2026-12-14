package sources

import (
	"net/http"
	"strings"

	domainhottopic "github.com/shanglihong/wasteland/backend/src/domain/hottopic"
)

const defaultIfanrURL = "https://www.ifanr.com/feed"

// NewIfanrFetcher 创建爱范儿 RSS 信源抓取器。
func NewIfanrFetcher(client *http.Client) domainhottopic.SourceFetcher {
	return newIfanrFetcherWithURL(client, defaultIfanrURL)
}

func newIfanrFetcherWithURL(client *http.Client, endpoint string) domainhottopic.SourceFetcher {
	return &rssFetcher{
		client:     client,
		sourceKey:  "ifanr",
		sourceName: "爱范儿",
		categoryID: domainhottopic.CategoryTech,
		endpoint:   endpoint,
		summaryTransforms: []func(string) string{
			func(s string) string {
				if idx := strings.Index(s, "#欢迎关注爱范儿官方微信公众号"); idx >= 0 {
					return s[:idx]
				}
				return s
			},
		},
	}
}
