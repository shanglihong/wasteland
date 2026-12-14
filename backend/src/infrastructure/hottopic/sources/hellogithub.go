package sources

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	domainhottopic "github.com/shanglihong/wasteland/backend/src/domain/hottopic"
)

const defaultHelloGitHubURL = "https://api.hellogithub.com/v1/?sort_by=featured&page=1"

var _ domainhottopic.SourceFetcher = (*helloGitHubFetcher)(nil)

var shanghaiLocation = time.FixedZone("CST", 8*3600)

type helloGitHubFetcher struct {
	client   *http.Client
	endpoint string
}

// NewHelloGitHubFetcher 创建 HelloGitHub 开源项目精选抓取器。
func NewHelloGitHubFetcher(client *http.Client) domainhottopic.SourceFetcher {
	return newHelloGitHubFetcherWithURL(client, defaultHelloGitHubURL)
}

func newHelloGitHubFetcherWithURL(client *http.Client, endpoint string) domainhottopic.SourceFetcher {
	return &helloGitHubFetcher{client: client, endpoint: endpoint}
}

func (f *helloGitHubFetcher) SourceKey() string  { return "hellogithub" }
func (f *helloGitHubFetcher) SourceName() string { return "HelloGitHub" }
func (f *helloGitHubFetcher) CategoryID() domainhottopic.CategoryID {
	return domainhottopic.CategoryDev
}

type helloGitHubResponse struct {
	Success bool `json:"success"`
	Data    []struct {
		ItemID      string `json:"item_id"`
		FullName    string `json:"full_name"`
		Title       string `json:"title"`
		Summary     string `json:"summary"`
		ClicksTotal int64  `json:"clicks_total"`
		UpdatedAt   string `json:"updated_at"`
	} `json:"data"`
}

func (f *helloGitHubFetcher) Fetch(ctx context.Context) ([]domainhottopic.RawTopic, error) {
	body, err := fetchURLBytes(ctx, f.client, f.endpoint)
	if err != nil {
		return nil, err
	}

	var payload helloGitHubResponse
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("decode hellogithub response: %w", err)
	}
	if !payload.Success {
		return nil, fmt.Errorf("hellogithub returned success=false")
	}

	topics := make([]domainhottopic.RawTopic, 0, min(len(payload.Data), maxFetchItems))
	for _, item := range payload.Data {
		id := strings.TrimSpace(item.ItemID)
		fullName := strings.TrimSpace(item.FullName)
		rawTitle := strings.TrimSpace(item.Title)
		if id == "" || (fullName == "" && rawTitle == "") {
			continue
		}

		title := rawTitle
		if fullName != "" && rawTitle != "" {
			title = fullName + "：" + rawTitle
		} else if fullName != "" {
			title = fullName
		}

		topics = append(topics, domainhottopic.RawTopic{
			SourceKey:   f.SourceKey(),
			SourceName:  f.SourceName(),
			CategoryID:  f.CategoryID(),
			ExternalID:  id,
			Title:       title,
			URL:         "https://hellogithub.com/repository/" + url.PathEscape(id),
			Summary:     cleanSummary(item.Summary),
			HeatLabel:   formatHeatValue(item.ClicksTotal, "浏览"),
			PublishedAt: parseHelloGitHubTime(item.UpdatedAt),
		})
		if len(topics) >= maxFetchItems {
			break
		}
	}
	return topics, nil
}

func parseHelloGitHubTime(raw string) *time.Time {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	if parsed, err := time.Parse(time.RFC3339, trimmed); err == nil {
		utc := parsed.UTC()
		return &utc
	}
	if parsed, err := time.ParseInLocation("2006-01-02T15:04:05", trimmed, shanghaiLocation); err == nil {
		utc := parsed.UTC()
		return &utc
	}
	return nil
}
