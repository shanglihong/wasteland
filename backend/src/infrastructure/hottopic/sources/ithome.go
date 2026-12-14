package sources

import (
	"net/http"

	domainhottopic "github.com/shanglihong/wasteland/backend/src/domain/hottopic"
)

const defaultITHomeURL = "https://www.ithome.com/rss/"

// NewITHomeFetcher 创建 IT之家 RSS 信源抓取器。
func NewITHomeFetcher(client *http.Client) domainhottopic.SourceFetcher {
	return newITHomeFetcherWithURL(client, defaultITHomeURL)
}

func newITHomeFetcherWithURL(client *http.Client, endpoint string) domainhottopic.SourceFetcher {
	return &rssFetcher{
		client:     client,
		sourceKey:  "ithome",
		sourceName: "IT之家",
		categoryID: domainhottopic.CategoryTech,
		endpoint:   endpoint,
	}
}
