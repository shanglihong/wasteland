package weread

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	domainnote "github.com/shanglihong/wasteland/backend/src/domain/reading/note"
	domainuser "github.com/shanglihong/wasteland/backend/src/domain/user"
	"github.com/shanglihong/wasteland/backend/src/utils"
)

const (
	bookBookmarkListAPIName = "/book/bookmarklist"
	reviewListAPIName       = "/review/list/mine"
	bookChapterInfoAPIName  = "/book/chapterinfo"
	userNotebooksAPIName    = "/user/notebooks"
	reviewPageCount         = 20
	maxReviewPages          = 50
	notebooksPageCount      = 100
	maxNotebooksPages       = 20
)

var (
	_ domainnote.ExternalNoteFetcher        = (*NoteFetcher)(nil)
	_ domainnote.ExternalNoteChangeDetector = (*NoteFetcher)(nil)
)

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
	ChapterIdx   int       `json:"chapterIdx"`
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
	HasMore int                 `json:"hasMore"`
	SyncKey int64               `json:"synckey"`
}

type userNotebooksResponse struct {
	HasMore int `json:"hasMore"`
	Books   []struct {
		BookID      string `json:"bookId"`
		NoteCount   int    `json:"noteCount"`
		ReviewCount int    `json:"reviewCount"`
		Sort        int64  `json:"sort"`
	} `json:"books"`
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
		reviewItems     []reviewItemWrapper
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
		items, err := f.fetchAllMineReviews(callCtx, apiKey, trimmedBookID)
		if err != nil {
			reviewErr = err
			cancel()
			return
		}
		reviewItems = items
	}()

	wg.Wait()

	// 优先上报凭据拒绝错误；其次优先上报非 context.Canceled 的真实根因错误，避免被连带取消掩盖。
	if errors.Is(bookmarkErr, domainnote.ErrExternalNoteCredentialRejected) {
		return nil, bookmarkErr
	}
	if errors.Is(reviewErr, domainnote.ErrExternalNoteCredentialRejected) {
		return nil, reviewErr
	}
	if bookmarkErr != nil && !errors.Is(bookmarkErr, context.Canceled) {
		return nil, bookmarkErr
	}
	if reviewErr != nil && !errors.Is(reviewErr, context.Canceled) {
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

	// 若个人想法中存在不在 /book/bookmarklist chapters 里的章节，按需补查 /book/chapterinfo 获取精确 chapterIdx 与标题。
	if needsChapterInfoSupplement(reviewItems, chapterMap) {
		if extraChapters, chErr := f.fetchBookChapters(ctx, apiKey, trimmedBookID); chErr == nil {
			for uid, meta := range extraChapters {
				if _, exists := chapterMap[uid]; !exists {
					chapterMap[uid] = meta
				}
			}
		} else if errors.Is(chErr, domainnote.ErrExternalNoteCredentialRejected) {
			return nil, chErr
		}
	}

	out := make([]domainnote.RawExternalNote, 0, len(bookmarkPayload.Updated)+len(reviewItems))

	for _, bm := range bookmarkPayload.Updated {
		bmID := strings.TrimSpace(string(bm.BookmarkID))
		if bmID == "" {
			continue
		}
		chapterUID := normalizeWeReadChapterUID(string(bm.ChapterUID))
		chapterRef, chapterTitle, chapterOrder := resolveWeReadChapter(chapterUID, bm.ChapterName, 0, chapterMap)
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

	for _, item := range reviewItems {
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
		chapterRef, chapterTitle, chapterOrder := resolveWeReadChapter(chapterUID, rawChapterName, entry.ChapterIdx, chapterMap)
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

// fetchAllMineReviews 按官方 notes.md 规范通过 synckey 游标翻页拉取单书全部个人想法与点评。
func (f *NoteFetcher) fetchAllMineReviews(
	ctx context.Context,
	apiKey string,
	sourceBookID string,
) ([]reviewItemWrapper, error) {
	var (
		all     []reviewItemWrapper
		syncKey int64
	)
	for range maxReviewPages {
		res, err := f.gateway.Call(
			ctx,
			apiKey,
			reviewListAPIName,
			map[string]any{
				"bookid":  sourceBookID,
				"count":   reviewPageCount,
				"synckey": syncKey,
			},
			defaultGatewayMaxBodyBytes,
		)
		if err != nil {
			return nil, mapGatewayNoteError(err)
		}
		var page reviewListResponse
		if err := json.Unmarshal(res.Body, &page); err != nil {
			return nil, fmt.Errorf("decode weread %s response: %w: %w", reviewListAPIName, domainnote.ErrExternalNoteUpstreamUnavailable, err)
		}
		all = append(all, page.Reviews...)
		if page.HasMore != 1 || page.SyncKey == 0 || page.SyncKey == syncKey || len(page.Reviews) == 0 {
			break
		}
		syncKey = page.SyncKey
	}
	return all, nil
}

// FetchLatestNoteTimes 按官方 notes.md 规范通过 /user/notebooks（count + lastSort 游标分页）
// 获取所有存在可导出笔记（划线或想法）书籍的最近笔记时间，供定时同步跳过无变化书籍。
func (f *NoteFetcher) FetchLatestNoteTimes(ctx context.Context, apiKey string) (map[string]time.Time, error) {
	if f == nil || f.gateway == nil {
		return nil, fmt.Errorf("weread note fetcher is not initialized: %w", domainnote.ErrExternalNoteUpstreamUnavailable)
	}

	latestTimes := make(map[string]time.Time)
	var lastSort int64
	for range maxNotebooksPages {
		params := map[string]any{"count": notebooksPageCount}
		if lastSort > 0 {
			params["lastSort"] = lastSort
		}
		res, err := f.gateway.Call(ctx, apiKey, userNotebooksAPIName, params, defaultGatewayMaxBodyBytes)
		if err != nil {
			return nil, mapGatewayNoteError(err)
		}
		var page userNotebooksResponse
		if err := json.Unmarshal(res.Body, &page); err != nil {
			return nil, fmt.Errorf("decode weread %s response: %w: %w", userNotebooksAPIName, domainnote.ErrExternalNoteUpstreamUnavailable, err)
		}
		for _, b := range page.Books {
			bookID := strings.TrimSpace(b.BookID)
			if bookID == "" {
				continue
			}
			// 仅当存在可导出内容（划线或想法）时纳入探测；纯书签不触发单书同步。
			if b.NoteCount <= 0 && b.ReviewCount <= 0 {
				continue
			}
			latestTimes[bookID] = utils.ParseUnixTimestampUTC(b.Sort)
		}
		if page.HasMore != 1 || len(page.Books) == 0 {
			break
		}
		nextSort := page.Books[len(page.Books)-1].Sort
		if nextSort <= 0 || nextSort == lastSort {
			break
		}
		lastSort = nextSort
	}
	return latestTimes, nil
}

func needsChapterInfoSupplement(reviews []reviewItemWrapper, chapterMap map[string]weReadChapterMeta) bool {
	for _, item := range reviews {
		entry := item.reviewEntryPayload
		if item.Review != nil {
			entry = *item.Review
		}
		uid := normalizeWeReadChapterUID(string(entry.ChapterUID))
		if uid == "" {
			continue
		}
		if _, ok := chapterMap[uid]; !ok {
			return true
		}
	}
	return false
}

func (f *NoteFetcher) fetchBookChapters(ctx context.Context, apiKey string, sourceBookID string) (map[string]weReadChapterMeta, error) {
	res, err := f.gateway.Call(
		ctx,
		apiKey,
		bookChapterInfoAPIName,
		map[string]any{"bookId": sourceBookID},
		defaultGatewayMaxBodyBytes,
	)
	if err != nil {
		return nil, mapGatewayNoteError(err)
	}
	var payload struct {
		Chapters []struct {
			ChapterUID flexToken `json:"chapterUid"`
			ChapterIdx int       `json:"chapterIdx"`
			Title      string    `json:"title"`
		} `json:"chapters"`
	}
	if err := json.Unmarshal(res.Body, &payload); err != nil {
		return nil, fmt.Errorf("decode weread %s response: %w: %w", bookChapterInfoAPIName, domainnote.ErrExternalNoteUpstreamUnavailable, err)
	}
	out := make(map[string]weReadChapterMeta, len(payload.Chapters))
	for i, ch := range payload.Chapters {
		uid := normalizeWeReadChapterUID(string(ch.ChapterUID))
		if uid == "" {
			continue
		}
		order := ch.ChapterIdx
		if order <= 0 {
			order = i + 1
		}
		out[uid] = weReadChapterMeta{
			Title: strings.TrimSpace(ch.Title),
			Order: order,
		}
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
	fallbackOrder int,
	chapters map[string]weReadChapterMeta,
) (chapterRef string, chapterTitle string, chapterOrder int) {
	if chapterUID != "" {
		chapterRef = "weread:" + chapterUID
		if meta, ok := chapters[chapterUID]; ok {
			chapterTitle = meta.Title
			chapterOrder = meta.Order
		} else if fallbackOrder > 0 {
			chapterOrder = fallbackOrder
		}
	} else if fallbackOrder > 0 {
		chapterOrder = fallbackOrder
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
