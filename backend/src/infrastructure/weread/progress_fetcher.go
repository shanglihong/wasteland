package weread

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	domainbook "github.com/shanglihong/wasteland/backend/src/domain/reading/book"
	domainuser "github.com/shanglihong/wasteland/backend/src/domain/user"
	"github.com/shanglihong/wasteland/backend/src/utils"
)

const (
	shelfSyncAPIName       = "/shelf/sync"
	bookGetProgressAPIName = "/book/getprogress"
)

var (
	_ domainbook.WeReadShelfFetcher        = (*ProgressFetcher)(nil)
	_ domainbook.WeReadBookProgressFetcher = (*ProgressFetcher)(nil)
)

// ProgressFetcher 基于微信读书官方 Agent Gateway 实现用户书架与单书进度抓取端口（无状态、并发安全）。
type ProgressFetcher struct {
	gateway *GatewayClient
}

// NewProgressFetcher 创建微信读书个人阅读进度抓取适配器。
func NewProgressFetcher(gateway *GatewayClient) (*ProgressFetcher, error) {
	if gateway == nil {
		return nil, errors.New("weread gateway client must not be nil")
	}
	return &ProgressFetcher{gateway: gateway}, nil
}

type shelfSyncResponse struct {
	Books []struct {
		BookID         string `json:"bookId"`
		Title          string `json:"title"`
		Author         string `json:"author"`
		Cover          string `json:"cover"`
		Category       string `json:"category"`
		ReadUpdateTime int64  `json:"readUpdateTime"`
		FinishReading  int    `json:"finishReading"`
		Secret         int    `json:"secret"`
		ReaderLink     string `json:"readerLink"`
	} `json:"books"`
}

type bookProgressResponse struct {
	BookID string `json:"bookId"`
	Book   *struct {
		Progress          int   `json:"progress"`
		UpdateTime        int64 `json:"updateTime"`
		RecordReadingTime int   `json:"recordReadingTime"`
	} `json:"book"`
}

// FetchShelfBooks 调用 /shelf/sync 拉取用户书架中的电子书一等集合（不含 albums 有声书）。
func (f *ProgressFetcher) FetchShelfBooks(ctx context.Context, apiKey string) (domainbook.RawShelfBooks, error) {
	if f == nil || f.gateway == nil {
		return nil, fmt.Errorf("weread progress fetcher is not initialized: %w", domainbook.ErrProgressUpstreamUnavailable)
	}

	res, err := f.gateway.Call(ctx, apiKey, shelfSyncAPIName, nil, defaultGatewayMaxBodyBytes)
	if err != nil {
		return nil, mapGatewayProgressError(err)
	}
	if !res.HasErrCode {
		if _, hasBooks := res.Fields["books"]; !hasBooks {
			return nil, fmt.Errorf("weread /shelf/sync response missing books field: %w", domainbook.ErrProgressUpstreamUnavailable)
		}
	}

	var payload shelfSyncResponse
	if err := json.Unmarshal(res.Body, &payload); err != nil {
		return nil, fmt.Errorf("decode weread /shelf/sync response: %w: %w", domainbook.ErrProgressUpstreamUnavailable, err)
	}

	books := make(domainbook.RawShelfBooks, 0, len(payload.Books))
	for _, entry := range payload.Books {
		bookID := strings.TrimSpace(entry.BookID)
		title := strings.TrimSpace(entry.Title)
		if bookID == "" || title == "" {
			continue
		}

		books = append(books, domainbook.RawShelfBook{
			BookID:         bookID,
			Title:          title,
			Author:         strings.TrimSpace(entry.Author),
			Cover:          utils.SanitizeHTTPURL(entry.Cover, false),
			Genre:          extractLeafCategory(entry.Category),
			ReadUpdateTime: utils.ParseUnixTimestampUTC(entry.ReadUpdateTime),
			FinishReading:  entry.FinishReading == 1,
			Secret:         entry.Secret == 1,
			URL:            resolveWeReadBookURL(entry.ReaderLink, title),
		})
	}
	return books, nil
}

// FetchBookProgress 调用 /book/getprogress 拉取单本书的精确阅读进度与最后阅读时间。
func (f *ProgressFetcher) FetchBookProgress(
	ctx context.Context,
	apiKey string,
	bookID string,
) (domainbook.RawBookProgress, error) {
	if f == nil || f.gateway == nil {
		return domainbook.RawBookProgress{}, fmt.Errorf("weread progress fetcher is not initialized: %w", domainbook.ErrProgressUpstreamUnavailable)
	}

	trimmedBookID := strings.TrimSpace(bookID)
	if trimmedBookID == "" {
		return domainbook.RawBookProgress{}, fmt.Errorf("bookId must not be empty: %w", domainbook.ErrProgressUpstreamUnavailable)
	}

	res, err := f.gateway.Call(
		ctx,
		apiKey,
		bookGetProgressAPIName,
		map[string]any{"bookId": trimmedBookID},
		smallGatewayMaxBodyBytes,
	)
	if err != nil {
		return domainbook.RawBookProgress{}, mapGatewayProgressError(err)
	}

	if !res.HasErrCode {
		_, hasBook := res.Fields["book"]
		_, hasBookID := res.Fields["bookId"]
		if !hasBook && !hasBookID {
			return domainbook.RawBookProgress{}, fmt.Errorf("weread /book/getprogress response missing book field: %w", domainbook.ErrProgressUpstreamUnavailable)
		}
	}

	var payload bookProgressResponse
	if err := json.Unmarshal(res.Body, &payload); err != nil {
		return domainbook.RawBookProgress{}, fmt.Errorf("decode weread /book/getprogress response: %w: %w", domainbook.ErrProgressUpstreamUnavailable, err)
	}

	out := domainbook.RawBookProgress{
		BookID: trimmedBookID,
	}
	if payload.Book != nil {
		out.Progress = payload.Book.Progress
		out.UpdateTime = utils.ParseUnixTimestampUTC(payload.Book.UpdateTime)
		if payload.Book.RecordReadingTime > 0 {
			out.ReadingSeconds = payload.Book.RecordReadingTime
		}
	}
	return out, nil
}

func mapGatewayProgressError(err error) error {
	if errors.Is(err, errGatewayRejected) || errors.Is(err, domainuser.ErrInvalidCredentialSecret) {
		return fmt.Errorf("%w: %w", domainbook.ErrProgressWeReadKeyRejected, err)
	}
	return fmt.Errorf("%w: %w", domainbook.ErrProgressUpstreamUnavailable, err)
}
