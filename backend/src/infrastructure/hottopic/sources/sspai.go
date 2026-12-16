package sources

import (
	"net/http"
	"strings"

	domainhottopic "github.com/shanglihong/wasteland/backend/src/domain/hottopic"
)

const defaultSSPAIURL = "https://sspai.com/feed"

// NewSSPAIFetcher 创建少数派 RSS 信源抓取器。
func NewSSPAIFetcher(client *http.Client) domainhottopic.SourceFetcher {
	return newSSPAIFetcherWithURL(client, defaultSSPAIURL)
}

func newSSPAIFetcherWithURL(client *http.Client, endpoint string) domainhottopic.SourceFetcher {
	return newRSSFetcher(client, "sspai", "少数派", domainhottopic.CategoryTech, endpoint, func(s string) string {
		return strings.ReplaceAll(s, "查看全文", "")
	})
}
