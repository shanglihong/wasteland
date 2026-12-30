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
	return newRSSFetcher(client, "ifanr", "爱范儿", domainhottopic.CategoryTech, endpoint, func(s string) string {
		if before, _, ok := strings.Cut(s, "#欢迎关注爱范儿官方微信公众号"); ok {
			return before
		}
		return s
	})
}
