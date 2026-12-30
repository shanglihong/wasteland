package weread

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"

	domainnote "github.com/shanglihong/wasteland/backend/src/domain/reading/note"
	domainuser "github.com/shanglihong/wasteland/backend/src/domain/user"
	"github.com/shanglihong/wasteland/backend/src/utils"
)

const (
	bookBookmarkListAPIName = "/book/bookmarklist"
	reviewListAPIName       = "/review/list"
)

var _ domainnote.ExternalNoteFetcher = (*NoteFetcher)(nil)

// NoteFetcher 基于微信读书官方 Agent Gateway 实现单书划线与个人想法抓取端口（无状态、并发安全）。
type NoteFetcher struct {
	gateway *GatewayClient
}

// NewNoteFetcher 创建微信读书笔记抓取适配器。
func NewNoteFetcher(gateway *GatewayClient) (*NoteFetcher, error) {
	if gateway == nil {
		return nil, errors.New("weread gateway client must not be nil")
	}
	return &NoteFetcher{gateway: gateway}, nil
}

// Source 返回本适配器对应的标准外部导入源枚举。
func (f *NoteFetcher) Source() domainnote.NoteSource {
	return domainnote.NoteSourceWeReadSync
}

type flexToken string

func (t *flexToken) UnmarshalJSON(data []byte) error {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" || trimmed == "null" {
		*t = ""
		return nil
	}
	if strings.HasPrefix(trimmed, "\"") {
		var s string
		if err := json.Unmarshal(data, &s); err != nil {
			return err
		}
		*t = flexToken(strings.TrimSpace(s))
		return nil
	}
	var num json.Number
	if err := json.Unmarshal(data, &num); err != nil {
		return err
	}
	*t = flexToken(strings.TrimSpace(num.String()))
	return nil
}

type bookmarkListResponse struct {
	Chapters []struct {
		ChapterUID flexToken `json:"chapterUid"`
		ChapterIdx int       `json:"chapterIdx"`
		Title      string    `json:"title"`
	} `json:"chapters"`
	Updated []struct {
		BookmarkID  flexToken `json:"bookmarkId"`
		ChapterUID  flexToken `json:"chapterUid"`
		ChapterName string    `json:"chapterName"`
		MarkText    string    `json:"markText"`
		Range       string    `json:"range"`
		CreateTime  int64     `json:"createTime"`
		ReaderLink  string    `json:"readerLink"`
	} `json:"updated"`
}

type reviewEntryPayload struct {
	ReviewID     flexToken `json:"reviewId"`
	ChapterUID   flexToken `json:"chapterUid"`
	ChapterTitle string    `json:"chapterTitle"`
	ChapterName  string    `json:"chapterName"`
	Abstract     string    `json:"abstract"`
	Content      string    `json:"content"`
	Range        string    `json:"range"`
	CreateTime   int64     `json:"createTime"`
	ReaderLink   string    `json:"readerLink"`
}

type reviewItemWrapper struct {
	ReviewID flexToken           `json:"reviewId"`
	Review   *reviewEntryPayload `json:"review"`
	reviewEntryPayload
}

type reviewListResponse struct {
	Reviews []reviewItemWrapper `json:"reviews"`
}

type weReadChapterMeta struct {
	Title string
	Order int
}

// FetchBookNotes 并行调用微信读书 /book/bookmarklist 与 /review/list，将划线与个人想法标准化为平台无关列表。
func (f *NoteFetcher) FetchBookNotes(
	ctx context.Context,
	apiKey string,
	sourceBookID string,
) ([]domainnote.RawExternalNote, error) {
	if f == nil || f.gateway == nil {
		return nil, fmt.Errorf("weread note fetcher is not initialized: %w", domainnote.ErrExternalNoteUpstreamUnavailable)
	}
	trimmedBookID := strings.TrimSpace(sourceBookID)
	if trimmedBookID == "" {
		return nil, fmt.Errorf("sourceBookId must not be empty: %w", domainnote.ErrExternalNoteUpstreamUnavailable)
	}

	callCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		bookmarkPayload bookmarkListResponse
		reviewPayload   reviewListResponse
		bookmarkErr     error
		reviewErr       error
		wg              sync.WaitGroup
	)

	wg.Add(2)
	go func() {
		defer wg.Done()
		res, err := f.gateway.Call(
			callCtx,
			apiKey,
			bookBookmarkListAPIName,
			map[string]any{"bookId": trimmedBookID},
			defaultGatewayMaxBodyBytes,
		)
		if err != nil {
			bookmarkErr = mapGatewayNoteError(err)
			cancel()
			return
		}
		if err := json.Unmarshal(res.Body, &bookmarkPayload); err != nil {
			bookmarkErr = fmt.Errorf("decode weread %s response: %w: %w", bookBookmarkListAPIName, domainnote.ErrExternalNoteUpstreamUnavailable, err)
			cancel()
			return
		}
	}()

	go func() {
		defer wg.Done()
		res, err := f.gateway.Call(
			callCtx,
			apiKey,
			reviewListAPIName,
			map[string]any{
				"bookId":   trimmedBookID,
				"listType": 11,
				"mine":     1,
				"synckey":  0,
			},
			defaultGatewayMaxBodyBytes,
		)
		if err != nil {
			reviewErr = mapGatewayNoteError(err)
			cancel()
			return
		}
		if err := json.Unmarshal(res.Body, &reviewPayload); err != nil {
			reviewErr = fmt.Errorf("decode weread %s response: %w: %w", reviewListAPIName, domainnote.ErrExternalNoteUpstreamUnavailable, err)
			cancel()
			return
		}
	}()

	wg.Wait()

	// 优先上报凭据拒绝错误，确保调用方及时触发熔断与重新绑定提示。
	if errors.Is(bookmarkErr, domainnote.ErrExternalNoteCredentialRejected) {
		return nil, bookmarkErr
	}
	if errors.Is(reviewErr, domainnote.ErrExternalNoteCredentialRejected) {
		return nil, reviewErr
	}
	if bookmarkErr != nil {
		return nil, bookmarkErr
	}
	if reviewErr != nil {
		return nil, reviewErr
	}

	chapterMap := make(map[string]weReadChapterMeta, len(bookmarkPayload.Chapters))
	for i, ch := range bookmarkPayload.Chapters {
		uid := normalizeWeReadChapterUID(string(ch.ChapterUID))
		if uid == "" {
			continue
		}
		order := ch.ChapterIdx
		if order <= 0 {
			order = i + 1
		}
		chapterMap[uid] = weReadChapterMeta{
			Title: strings.TrimSpace(ch.Title),
			Order: order,
		}
	}

	out := make([]domainnote.RawExternalNote, 0, len(bookmarkPayload.Updated)+len(reviewPayload.Reviews))

	for _, bm := range bookmarkPayload.Updated {
		bmID := strings.TrimSpace(string(bm.BookmarkID))
		if bmID == "" {
			continue
		}
		chapterUID := normalizeWeReadChapterUID(string(bm.ChapterUID))
		chapterRef, chapterTitle, chapterOrder := resolveWeReadChapter(chapterUID, bm.ChapterName, chapterMap)
		out = append(out, domainnote.RawExternalNote{
			SourceRefID:  "bookmark:" + bmID,
			ChapterRef:   chapterRef,
			ChapterTitle: chapterTitle,
			ChapterOrder: chapterOrder,
			RangeKey:     strings.TrimSpace(bm.Range),
			Kind:         domainnote.ExternalNoteKindHighlight,
			QuoteText:    bm.MarkText,
			Location:     chapterTitle,
			SourceURL:    bm.ReaderLink,
			CreatedAt:    utils.ParseUnixTimestampUTC(bm.CreateTime),
		})
	}

	for _, item := range reviewPayload.Reviews {
		entry := item.reviewEntryPayload
		if item.Review != nil {
			entry = *item.Review
		}
		reviewID := utils.FirstNonEmpty(string(entry.ReviewID), string(item.ReviewID))
		if reviewID == "" {
			continue
		}
		chapterUID := normalizeWeReadChapterUID(string(entry.ChapterUID))
		rawChapterName := utils.FirstNonEmpty(entry.ChapterTitle, entry.ChapterName)
		chapterRef, chapterTitle, chapterOrder := resolveWeReadChapter(chapterUID, rawChapterName, chapterMap)
		out = append(out, domainnote.RawExternalNote{
			SourceRefID:  "review:" + reviewID,
			ChapterRef:   chapterRef,
			ChapterTitle: chapterTitle,
			ChapterOrder: chapterOrder,
			RangeKey:     strings.TrimSpace(entry.Range),
			Kind:         domainnote.ExternalNoteKindThought,
			QuoteText:    entry.Abstract,
			ThoughtText:  entry.Content,
			Location:     chapterTitle,
			SourceURL:    entry.ReaderLink,
			CreatedAt:    utils.ParseUnixTimestampUTC(entry.CreateTime),
		})
	}

	return out, nil
}

func normalizeWeReadChapterUID(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "0" {
		return ""
	}
	return trimmed
}

func resolveWeReadChapter(
	chapterUID string,
	fallbackTitle string,
	chapters map[string]weReadChapterMeta,
) (chapterRef string, chapterTitle string, chapterOrder int) {
	if chapterUID != "" {
		chapterRef = "weread:" + chapterUID
		if meta, ok := chapters[chapterUID]; ok {
			chapterTitle = meta.Title
			chapterOrder = meta.Order
		} else if parsed, err := strconv.Atoi(chapterUID); err == nil && parsed > 0 {
			chapterOrder = parsed
		}
	}
	if chapterTitle == "" {
		chapterTitle = strings.TrimSpace(fallbackTitle)
	}
	return chapterRef, chapterTitle, chapterOrder
}

func mapGatewayNoteError(err error) error {
	if errors.Is(err, errGatewayRejected) || errors.Is(err, domainuser.ErrInvalidCredentialSecret) {
		return fmt.Errorf("%w: %w", domainnote.ErrExternalNoteCredentialRejected, err)
	}
	return fmt.Errorf("%w: %w", domainnote.ErrExternalNoteUpstreamUnavailable, err)
}
