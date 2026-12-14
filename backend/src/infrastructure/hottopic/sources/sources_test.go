package sources

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	domainhottopic "github.com/shanglihong/wasteland/backend/src/domain/hottopic"
)

type roundTripFunc func(req *http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return fn(req)
}

func newStubHTTPClient(status int, body string) *http.Client {
	return &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: status,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader(body)),
				Request:    req,
			}, nil
		}),
	}
}

func TestThePaperFetcher(t *testing.T) {
	client := newStubHTTPClient(http.StatusOK, `{
		"resultCode": 1,
		"data": {
			"hotNews": [
				{"contId":"34692341","name":"澎湃测试新闻","interactionNum":"75","praiseTimes":"173","pubTimeLong":1797180468000}
			]
		}
	}`)

	f := newThePaperFetcherWithURL(client, "https://example.test/thepaper")
	topics, err := f.Fetch(context.Background())
	if err != nil {
		t.Fatalf("Fetch error: %v", err)
	}
	if len(topics) != 1 || topics[0].ExternalID != "34692341" || topics[0].HeatLabel != "75 互动" || topics[0].PublishedAt == nil {
		t.Fatalf("unexpected topics: %+v", topics)
	}
	if !strings.HasSuffix(topics[0].URL, "newsDetail_forward_34692341") {
		t.Fatalf("unexpected url: %s", topics[0].URL)
	}
}

func TestQQNewsFetcher(t *testing.T) {
	client := newStubHTTPClient(http.StatusOK, `{
		"ret": 0,
		"idlist": [{
			"newslist": [
				{"id":"TIP1","articletype":"560","title":"顶部说明"},
				{"id":"20261214A1","articletype":"0","title":"腾讯测试新闻","url":"https://view.inews.qq.com/a/20261214A1","abstract":"这是摘要内容","comments":315,"timestamp":1797180341}
			]
		}]
	}`)

	f := newQQNewsFetcherWithURL(client, "https://example.test/qqnews")
	topics, err := f.Fetch(context.Background())
	if err != nil {
		t.Fatalf("Fetch error: %v", err)
	}
	if len(topics) != 1 || topics[0].ExternalID != "20261214A1" || topics[0].Summary != "这是摘要内容" || topics[0].HeatLabel != "315 讨论" {
		t.Fatalf("unexpected topics: %+v", topics)
	}
}

func TestToutiaoFetcher(t *testing.T) {
	client := newStubHTTPClient(http.StatusOK, `{
		"data": [
			{"ClusterIdStr":"7718935926","Title":"头条热榜测试","Url":"https://www.toutiao.com/article/1","HotValue":"26689069"}
		]
	}`)

	f := newToutiaoFetcherWithURL(client, "https://example.test/toutiao")
	topics, err := f.Fetch(context.Background())
	if err != nil {
		t.Fatalf("Fetch error: %v", err)
	}
	if len(topics) != 1 || topics[0].HeatLabel != "2668.9 万热度" {
		t.Fatalf("unexpected topics: %+v", topics)
	}
}

func TestRSSFetchers(t *testing.T) {
	client := newStubHTTPClient(http.StatusOK, `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0">
  <channel>
    <title>测试源</title>
    <item>
      <title>科技新品评测</title>
      <link>https://sspai.com/post/120610</link>
      <description>&lt;p&gt;这是一段&lt;b&gt;加粗&lt;/b&gt;正文&lt;/p&gt;&lt;a href="https://sspai.com/post/120610"&gt;查看全文&lt;/a&gt;</description>
      <pubDate>Mon, 14 Dec 2026 10:00:14 +0800</pubDate>
    </item>
  </channel>
</rss>`)

	f := newSSPAIFetcherWithURL(client, "https://example.test/rss")
	topics, err := f.Fetch(context.Background())
	if err != nil {
		t.Fatalf("Fetch error: %v", err)
	}
	if len(topics) != 1 || topics[0].CategoryID != domainhottopic.CategoryTech {
		t.Fatalf("unexpected topics: %+v", topics)
	}
	if topics[0].Summary != "这是一段 加粗 正文" {
		t.Fatalf("unexpected cleaned summary: %q", topics[0].Summary)
	}
	if topics[0].PublishedAt == nil {
		t.Fatal("expected parsed publishedAt")
	}

	itFetcher := newITHomeFetcherWithURL(client, "https://example.test/ithome")
	if itFetcher.SourceKey() != "ithome" || itFetcher.CategoryID() != domainhottopic.CategoryTech {
		t.Fatalf("unexpected ithome fetcher metadata: %s / %s", itFetcher.SourceKey(), itFetcher.CategoryID())
	}
}

func TestJuejinFetcher(t *testing.T) {
	client := newStubHTTPClient(http.StatusOK, `{
		"err_no": 0,
		"data": [
			{
				"content": {"content_id": "7718429092", "title": "Go 并发实践", "brief": "深入解析 Go 调度器"},
				"content_counter": {"hot_rank": 12800, "view": 5000}
			}
		]
	}`)

	f := newJuejinFetcherWithURL(client, "https://example.test/juejin")
	topics, err := f.Fetch(context.Background())
	if err != nil {
		t.Fatalf("Fetch error: %v", err)
	}
	if len(topics) != 1 || topics[0].CategoryID != domainhottopic.CategoryDev || topics[0].URL != "https://juejin.cn/post/7718429092" || topics[0].HeatLabel != "1.3 万热度" {
		t.Fatalf("unexpected topics: %+v", topics)
	}
}

func TestHelloGitHubFetcher(t *testing.T) {
	client := newStubHTTPClient(http.StatusOK, `{
		"success": true,
		"data": [
			{
				"item_id": "79535c08dcab4a81",
				"full_name": "baidu-baige/LoongSage",
				"title": "轻量易用的大模型强化学习框架",
				"summary": "面向前沿大模型的工业级高效 RL 框架",
				"clicks_total": 2913,
				"updated_at": "2026-11-27T20:24:11"
			}
		]
	}`)

	f := newHelloGitHubFetcherWithURL(client, "https://example.test/hellogithub")
	topics, err := f.Fetch(context.Background())
	if err != nil {
		t.Fatalf("Fetch error: %v", err)
	}
	if len(topics) != 1 || topics[0].CategoryID != domainhottopic.CategoryDev {
		t.Fatalf("unexpected topics: %+v", topics)
	}
	if topics[0].Title != "baidu-baige/LoongSage：轻量易用的大模型强化学习框架" ||
		topics[0].HeatLabel != "2913 浏览" ||
		topics[0].PublishedAt == nil ||
		topics[0].URL != "https://hellogithub.com/repository/79535c08dcab4a81" {
		t.Fatalf("unexpected hellogithub topic: %+v", topics[0])
	}
}

func TestInfoQAndIfanrFetchers(t *testing.T) {
	infoqClient := newStubHTTPClient(http.StatusOK, `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0"><channel><item>
  <title>架构实践</title>
  <link>https://www.infoq.cn/article/1</link>
  <description>&lt;div align='right'&gt;&lt;a href='https://www.infoq.cn/article/1'&gt;点击查看原文&gt;&lt;/a&gt;&lt;/div&gt;</description>
</item></channel></rss>`)
	infoq := newInfoQFetcherWithURL(infoqClient, "https://example.test/infoq")
	infoqTopics, err := infoq.Fetch(context.Background())
	if err != nil {
		t.Fatalf("InfoQ Fetch error: %v", err)
	}
	if len(infoqTopics) != 1 || infoqTopics[0].CategoryID != domainhottopic.CategoryDev || infoqTopics[0].Summary != "" {
		t.Fatalf("unexpected infoq topics: %+v", infoqTopics)
	}

	ifanrClient := newStubHTTPClient(http.StatusOK, `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0"><channel><item>
  <title>AI 硬件评测</title>
  <link>https://www.ifanr.com/1</link>
  <description><![CDATA[AI 手机的先行者退场<p>#欢迎关注爱范儿官方微信公众号：爱范儿</p>]]></description>
</item></channel></rss>`)
	ifanr := newIfanrFetcherWithURL(ifanrClient, "https://example.test/ifanr")
	ifanrTopics, err := ifanr.Fetch(context.Background())
	if err != nil {
		t.Fatalf("Ifanr Fetch error: %v", err)
	}
	if len(ifanrTopics) != 1 || ifanrTopics[0].CategoryID != domainhottopic.CategoryTech || ifanrTopics[0].Summary != "AI 手机的先行者退场" {
		t.Fatalf("unexpected ifanr topics: %+v", ifanrTopics)
	}
}

func TestFetcher_Non200ReturnsError(t *testing.T) {
	client := newStubHTTPClient(http.StatusBadGateway, "bad gateway")
	f := newToutiaoFetcherWithURL(client, "https://example.test/toutiao")
	if _, err := f.Fetch(context.Background()); err == nil {
		t.Fatal("expected error for non-200 status")
	}
}

func TestNormalizeHTTPURL(t *testing.T) {
	cases := []struct {
		raw  string
		want string
	}{
		{"https://example.com/a", "https://example.com/a"},
		{"http://example.com/b", "http://example.com/b"},
		{"//view.inews.qq.com/a/123", "https://view.inews.qq.com/a/123"},
		{"javascript:alert(1)", ""},
		{"/relative/path", ""},
		{"", ""},
	}
	for _, tc := range cases {
		if got := normalizeHTTPURL(tc.raw); got != tc.want {
			t.Errorf("normalizeHTTPURL(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}
}
