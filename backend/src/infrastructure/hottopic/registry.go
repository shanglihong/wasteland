package hottopic

import (
	"net/http"
	"time"

	domainhottopic "github.com/shanglihong/wasteland/backend/src/domain/hottopic"
	"github.com/shanglihong/wasteland/backend/src/infrastructure/hottopic/sources"
	"github.com/shanglihong/wasteland/backend/src/utils"
)

const defaultHTTPTimeout = 8 * time.Second

// NewHTTPClient 创建用于热点信源抓取的标准 HTTP 客户端，并限制恶意重定向。
func NewHTTPClient(timeout time.Duration) *http.Client {
	if timeout <= 0 {
		timeout = defaultHTTPTimeout
	}
	return &http.Client{
		Timeout:       timeout,
		CheckRedirect: utils.CheckPublicFetchRedirect,
		Transport:     utils.WrapLoggingTransport(nil, nil),
	}
}

// NewDefaultFetchers 按既定顺序注册所有启用的热点信源抓取器。
// 新增外部信源时，在 sources 子包中新增独立文件并在此处注册即可。
func NewDefaultFetchers(client *http.Client) []domainhottopic.SourceFetcher {
	if client == nil {
		client = NewHTTPClient(defaultHTTPTimeout)
	}
	return []domainhottopic.SourceFetcher{
		// 新闻分类（news）
		sources.NewThePaperFetcher(client),
		sources.NewQQNewsFetcher(client),
		sources.NewToutiaoFetcher(client),
		// 科技分类（tech）
		sources.NewSSPAIFetcher(client),
		sources.NewITHomeFetcher(client),
		sources.NewIfanrFetcher(client),
		// 开发分类（dev）
		sources.NewJuejinFetcher(client),
		sources.NewInfoQFetcher(client),
		sources.NewHelloGitHubFetcher(client),
	}
}
