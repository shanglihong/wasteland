package weread

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	domainnote "github.com/shanglihong/wasteland/backend/src/domain/reading/note"
	domainuser "github.com/shanglihong/wasteland/backend/src/domain/user"
	"github.com/shanglihong/wasteland/backend/src/utils"
)

const (
	bookBookmarkListAPIName    = "/book/bookmarklist"
	reviewListAPIName          = "/review/list/mine"
	bookChapterInfoAPIName     = "/book/chapterinfo"
	userNotebooksAPIName       = "/user/notebooks"
	reviewPageCount            = 20
	maxReviewPages             = 50
	notebooksPageCount         = 100
	maxNotebooksPages          = 20
	defaultBookChapterCacheTTL = 7 * 24 * time.Hour
)

var (
	_ domainnote.ExternalNoteFetcher        = (*NoteFetcher)(nil)
	_ domainnote.ExternalNoteChangeDetector = (*NoteFetcher)(nil)
)

// NoteFetcher 基于微信读书官方 Agent Gateway 实现单书划线与个人想法抓取端口（无状态、并发安全）。
type NoteFetcher struct {
	gateway         *GatewayClient
	chapterCache    domainnote.ExternalBookChapterCache
	chapterCacheTTL time.Duration
	logger          *slog.Logger
}

// NewNoteFetcher 创建微信读书笔记抓取适配器（不启用章节目录缓存，适用于单测或直连场景）。
func NewNoteFetcher(gateway *GatewayClient) (*NoteFetcher, error) {
	return NewNoteFetcherWithChapterCache(gateway, nil, 0, nil)
}

// NewNoteFetcherWithChapterCache 创建带可选跨用户章节目录长缓存的微信读书笔记抓取适配器。
func NewNoteFetcherWithChapterCache(
	gateway *GatewayClient,
	chapterCache domainnote.ExternalBookChapterCache,
	chapterCacheTTL time.Duration,
	logger *slog.Logger,
) (*NoteFetcher, error) {
	if gateway == nil {
		return nil, errors.New("weread gateway client must not be nil")
	}
	if chapterCacheTTL <= 0 {
		chapterCacheTTL = defaultBookChapterCacheTTL
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &NoteFetcher{
		gateway:         gateway,
		chapterCache:    chapterCache,
		chapterCacheTTL: chapterCacheTTL,
		logger:          logger,
	}, nil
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

type bookmarkEntryPayload struct {
	BookmarkID  flexToken `json:"bookmarkId"`
	ChapterUID  flexToken `json:"chapterUid"`
	ChapterName string    `json:"chapterName"`
	MarkText    string    `json:"markText"`
	Range       string    `json:"range"`
	CreateTime  int64     `json:"createTime"`
	ReaderLink  string    `json:"readerLink"`
}

type bookmarkListResponse struct {
	Chapters []struct {
		ChapterUID flexToken `json:"chapterUid"`
		ChapterIdx int       `json:"chapterIdx"`
		Title      string    `json:"title"`
	} `json:"chapters"`
	Updated []bookmarkEntryPayload `json:"updated"`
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

type resolvedChapterTarget struct {
	FolderUID    string
	FolderTitle  string
	FolderOrder  int
	HeadingUID   string
	HeadingTitle string
	HeadingOrder int
	RawTitle     string
}

// FetchBookNotes 并行拉取微信读书划线、个人想法与全书章节目录（优先命中 Redis 长缓存），
// 将笔记按一级章节归类为碎片目录、按二级章节归类为目录内小节标题，并保留原始章节作为同段合并标识与定位描述。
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
		bookmarkPayload   bookmarkListResponse
		reviewItems       []reviewItemWrapper
		bookChapters      []domainnote.ExternalBookChapter
		chaptersFromCache bool
		bookmarkErr       error
		reviewErr         error
		chapterErr        error
		wg                sync.WaitGroup
	)

	wg.Add(3)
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

	go func() {
		defer wg.Done()
		chapters, fromCache, err := f.loadBookChapters(callCtx, apiKey, trimmedBookID)
		if err != nil {
			// 仅凭据拒绝时中止全流程；其他目录接口异常降级为按原始章节归类，不阻断笔记同步。
			if errors.Is(err, domainnote.ErrExternalNoteCredentialRejected) {
				chapterErr = err
				cancel()
				return
			}
			if !errors.Is(err, context.Canceled) {
				f.logger.WarnContext(callCtx, "failed to load weread book chapterinfo, falling back to raw chapters",
					slog.String("source_book_id", trimmedBookID),
					slog.String("error", err.Error()),
				)
			}
			return
		}
		bookChapters = chapters
		chaptersFromCache = fromCache
	}()

	wg.Wait()

	// 优先上报凭据拒绝错误；其次优先上报非 context.Canceled 的真实根因错误，避免被连带取消掩盖。
	if errors.Is(bookmarkErr, domainnote.ErrExternalNoteCredentialRejected) {
		return nil, bookmarkErr
	}
	if errors.Is(reviewErr, domainnote.ErrExternalNoteCredentialRejected) {
		return nil, reviewErr
	}
	if errors.Is(chapterErr, domainnote.ErrExternalNoteCredentialRejected) {
		return nil, chapterErr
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

	hierarchyMap := buildChapterHierarchy(bookChapters)

	// 若命中缓存但本次笔记出现缓存里不存在的新 chapterUid（如连载新增章节），自动回源刷新一次目录缓存。
	if chaptersFromCache && hasUnresolvedChapterUID(bookmarkPayload.Updated, reviewItems, hierarchyMap) {
		refreshed, err := f.fetchAndCacheBookChapters(ctx, apiKey, trimmedBookID)
		if err != nil {
			if errors.Is(err, domainnote.ErrExternalNoteCredentialRejected) {
				return nil, err
			}
			f.logger.WarnContext(ctx, "failed to refresh weread book chapterinfo cache, keeping cached chapters",
				slog.String("source_book_id", trimmedBookID),
				slog.String("error", err.Error()),
			)
		} else if len(refreshed) > 0 {
			hierarchyMap = buildChapterHierarchy(refreshed)
		}
	}

	fallbackChapterMap := make(map[string]weReadChapterMeta, len(bookmarkPayload.Chapters))
	for i, ch := range bookmarkPayload.Chapters {
		uid := normalizeWeReadChapterUID(string(ch.ChapterUID))
		if uid == "" {
			continue
		}
		order := ch.ChapterIdx
		if order <= 0 {
			order = i + 1
		}
		fallbackChapterMap[uid] = weReadChapterMeta{
			Title: strings.TrimSpace(ch.Title),
			Order: order,
		}
	}

	out := make([]domainnote.RawExternalNote, 0, len(bookmarkPayload.Updated)+len(reviewItems))

	for _, bm := range bookmarkPayload.Updated {
		bmID := strings.TrimSpace(string(bm.BookmarkID))
		if bmID == "" {
			continue
		}
		chapterUID := normalizeWeReadChapterUID(string(bm.ChapterUID))
		resolved := resolveWeReadNoteChapter(chapterUID, bm.ChapterName, 0, hierarchyMap, fallbackChapterMap)
		out = append(out, domainnote.RawExternalNote{
			SourceRefID:     "bookmark:" + bmID,
			MergeChapterRef: resolved.mergeChapterRef,
			ChapterRef:      resolved.chapterRef,
			ChapterTitle:    resolved.chapterTitle,
			ChapterOrder:    resolved.chapterOrder,
			HeadingRef:      resolved.headingRef,
			HeadingTitle:    resolved.headingTitle,
			HeadingOrder:    resolved.headingOrder,
			RangeKey:        strings.TrimSpace(bm.Range),
			Kind:            domainnote.ExternalNoteKindHighlight,
			QuoteText:       bm.MarkText,
			Location:        resolved.location,
			SourceURL:       bm.ReaderLink,
			CreatedAt:       utils.ParseUnixTimestampUTC(bm.CreateTime),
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
		resolved := resolveWeReadNoteChapter(chapterUID, rawChapterName, entry.ChapterIdx, hierarchyMap, fallbackChapterMap)
		out = append(out, domainnote.RawExternalNote{
			SourceRefID:     "review:" + reviewID,
			MergeChapterRef: resolved.mergeChapterRef,
			ChapterRef:      resolved.chapterRef,
			ChapterTitle:    resolved.chapterTitle,
			ChapterOrder:    resolved.chapterOrder,
			HeadingRef:      resolved.headingRef,
			HeadingTitle:    resolved.headingTitle,
			HeadingOrder:    resolved.headingOrder,
			RangeKey:        strings.TrimSpace(entry.Range),
			Kind:            domainnote.ExternalNoteKindThought,
			QuoteText:       entry.Abstract,
			ThoughtText:     entry.Content,
			Location:        resolved.location,
			SourceURL:       entry.ReaderLink,
			CreatedAt:       utils.ParseUnixTimestampUTC(entry.CreateTime),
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

func (f *NoteFetcher) loadBookChapters(
	ctx context.Context,
	apiKey string,
	sourceBookID string,
) ([]domainnote.ExternalBookChapter, bool, error) {
	if f.chapterCache != nil {
		cached, hit, err := f.chapterCache.GetChapters(ctx, sourceBookID)
		if err != nil {
			f.logger.WarnContext(ctx, "failed to read weread chapter cache, falling back to gateway",
				slog.String("source_book_id", sourceBookID),
				slog.String("error", err.Error()),
			)
		} else if hit && len(cached) > 0 {
			return cached, true, nil
		}
	}
	chapters, err := f.fetchAndCacheBookChapters(ctx, apiKey, sourceBookID)
	if err != nil {
		return nil, false, err
	}
	return chapters, false, nil
}

func (f *NoteFetcher) fetchAndCacheBookChapters(
	ctx context.Context,
	apiKey string,
	sourceBookID string,
) ([]domainnote.ExternalBookChapter, error) {
	chapters, err := f.fetchBookChapters(ctx, apiKey, sourceBookID)
	if err != nil {
		return nil, err
	}
	if f.chapterCache != nil && len(chapters) > 0 {
		if saveErr := f.chapterCache.SaveChapters(ctx, sourceBookID, chapters, f.chapterCacheTTL); saveErr != nil {
			f.logger.WarnContext(ctx, "failed to save weread chapter cache",
				slog.String("source_book_id", sourceBookID),
				slog.String("error", saveErr.Error()),
			)
		}
	}
	return chapters, nil
}

func (f *NoteFetcher) fetchBookChapters(ctx context.Context, apiKey string, sourceBookID string) ([]domainnote.ExternalBookChapter, error) {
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
			Level      int       `json:"level"`
		} `json:"chapters"`
	}
	if err := json.Unmarshal(res.Body, &payload); err != nil {
		return nil, fmt.Errorf("decode weread %s response: %w: %w", bookChapterInfoAPIName, domainnote.ErrExternalNoteUpstreamUnavailable, err)
	}
	out := make([]domainnote.ExternalBookChapter, 0, len(payload.Chapters))
	for _, ch := range payload.Chapters {
		uid := normalizeWeReadChapterUID(string(ch.ChapterUID))
		if uid == "" {
			continue
		}
		out = append(out, domainnote.ExternalBookChapter{
			ChapterID: uid,
			Order:     ch.ChapterIdx,
			Title:     strings.TrimSpace(ch.Title),
			Level:     ch.Level,
		})
	}
	return out, nil
}

// buildChapterHierarchy 根据 /book/chapterinfo 的目录顺序与 level 字段构建每个 chapterUid 的一级目录与二级小节归属：
// - 跳过无标题占位节点，避免空标题父节导致其下子章节落入兜底目录；
// - 仅当全部有效章节均携带正数 Order 时按 Order 稳定排序，否则保持原始目录顺序；
// - 取有效 level > 0 的最小值作为基准一级层级 rootLevel（通常为 1）；
// - level == rootLevel -> 归属为一级目录，无二级小节；
// - level == rootLevel + 1 -> 归属至当前一级目录 + 自身作为二级小节；
// - level >= rootLevel + 2 -> 向上归并至当前一级目录 + 当前二级小节（若跳级无二级则落入一级目录章顶）；
// - 前置无一级父节点或全书无有效 level -> 兜底归属至自身作为独立目录。
func buildChapterHierarchy(chapters []domainnote.ExternalBookChapter) map[string]resolvedChapterTarget {
	if len(chapters) == 0 {
		return nil
	}

	sorted := make([]domainnote.ExternalBookChapter, 0, len(chapters))
	rootLevel := 0
	allPositiveOrder := true
	for _, ch := range chapters {
		uid := normalizeWeReadChapterUID(ch.ChapterID)
		title := strings.TrimSpace(ch.Title)
		if uid == "" || title == "" {
			continue
		}
		if ch.Order <= 0 {
			allPositiveOrder = false
		}
		item := domainnote.ExternalBookChapter{
			ChapterID: uid,
			Order:     ch.Order,
			Title:     title,
			Level:     ch.Level,
		}
		if item.Level > 0 && (rootLevel == 0 || item.Level < rootLevel) {
			rootLevel = item.Level
		}
		sorted = append(sorted, item)
	}
	if len(sorted) == 0 {
		return nil
	}

	if allPositiveOrder {
		slices.SortStableFunc(sorted, func(a, b domainnote.ExternalBookChapter) int {
			return cmp.Compare(a.Order, b.Order)
		})
	} else {
		for i := range sorted {
			sorted[i].Order = i + 1
		}
	}

	out := make(map[string]resolvedChapterTarget, len(sorted))
	if rootLevel == 0 {
		for _, ch := range sorted {
			out[ch.ChapterID] = resolvedChapterTarget{
				FolderUID:   ch.ChapterID,
				FolderTitle: ch.Title,
				FolderOrder: ch.Order,
				RawTitle:    ch.Title,
			}
		}
		return out
	}

	var (
		currentL1 *domainnote.ExternalBookChapter
		currentL2 *domainnote.ExternalBookChapter
	)
	for i := range sorted {
		ch := sorted[i]
		switch {
		case ch.Level <= 0 || ch.Level == rootLevel:
			c := ch
			currentL1 = &c
			currentL2 = nil
			out[ch.ChapterID] = resolvedChapterTarget{
				FolderUID:   c.ChapterID,
				FolderTitle: c.Title,
				FolderOrder: c.Order,
				RawTitle:    c.Title,
			}
		case ch.Level == rootLevel+1:
			if currentL1 == nil {
				out[ch.ChapterID] = resolvedChapterTarget{
					FolderUID:   ch.ChapterID,
					FolderTitle: ch.Title,
					FolderOrder: ch.Order,
					RawTitle:    ch.Title,
				}
				continue
			}
			c := ch
			currentL2 = &c
			out[ch.ChapterID] = resolvedChapterTarget{
				FolderUID:    currentL1.ChapterID,
				FolderTitle:  currentL1.Title,
				FolderOrder:  currentL1.Order,
				HeadingUID:   c.ChapterID,
				HeadingTitle: c.Title,
				HeadingOrder: c.Order,
				RawTitle:     c.Title,
			}
		default:
			if currentL1 == nil {
				out[ch.ChapterID] = resolvedChapterTarget{
					FolderUID:   ch.ChapterID,
					FolderTitle: ch.Title,
					FolderOrder: ch.Order,
					RawTitle:    ch.Title,
				}
				continue
			}
			target := resolvedChapterTarget{
				FolderUID:   currentL1.ChapterID,
				FolderTitle: currentL1.Title,
				FolderOrder: currentL1.Order,
				RawTitle:    ch.Title,
			}
			if currentL2 != nil {
				target.HeadingUID = currentL2.ChapterID
				target.HeadingTitle = currentL2.Title
				target.HeadingOrder = currentL2.Order
			}
			out[ch.ChapterID] = target
		}
	}
	return out
}

func hasUnresolvedChapterUID(
	bookmarks []bookmarkEntryPayload,
	reviews []reviewItemWrapper,
	hierarchy map[string]resolvedChapterTarget,
) bool {
	for _, bm := range bookmarks {
		uid := normalizeWeReadChapterUID(string(bm.ChapterUID))
		if uid != "" {
			if _, ok := hierarchy[uid]; !ok {
				return true
			}
		}
	}
	for _, item := range reviews {
		entry := item.reviewEntryPayload
		if item.Review != nil {
			entry = *item.Review
		}
		uid := normalizeWeReadChapterUID(string(entry.ChapterUID))
		if uid != "" {
			if _, ok := hierarchy[uid]; !ok {
				return true
			}
		}
	}
	return false
}

type resolvedWeReadNoteChapter struct {
	mergeChapterRef string
	chapterRef      string
	chapterTitle    string
	chapterOrder    int
	headingRef      string
	headingTitle    string
	headingOrder    int
	location        string
}

func resolveWeReadNoteChapter(
	chapterUID string,
	fallbackTitle string,
	fallbackOrder int,
	hierarchy map[string]resolvedChapterTarget,
	fallbackChapters map[string]weReadChapterMeta,
) resolvedWeReadNoteChapter {
	var out resolvedWeReadNoteChapter
	if chapterUID != "" {
		out.mergeChapterRef = "weread:" + chapterUID
		if target, ok := hierarchy[chapterUID]; ok {
			if target.FolderUID != "" {
				out.chapterRef = "weread:" + target.FolderUID
			}
			out.chapterTitle = target.FolderTitle
			out.chapterOrder = target.FolderOrder
			if target.HeadingUID != "" {
				out.headingRef = "weread:" + target.HeadingUID
				out.headingTitle = target.HeadingTitle
				out.headingOrder = target.HeadingOrder
			}
			out.location = utils.FirstNonEmpty(target.RawTitle, strings.TrimSpace(fallbackTitle), target.FolderTitle)
			return out
		}
		out.chapterRef = "weread:" + chapterUID
		if meta, ok := fallbackChapters[chapterUID]; ok {
			out.chapterTitle = meta.Title
			out.chapterOrder = meta.Order
		} else if fallbackOrder > 0 {
			out.chapterOrder = fallbackOrder
		}
	} else if fallbackOrder > 0 {
		out.chapterOrder = fallbackOrder
	}
	if out.chapterTitle == "" {
		out.chapterTitle = strings.TrimSpace(fallbackTitle)
	}
	out.location = utils.FirstNonEmpty(strings.TrimSpace(fallbackTitle), out.chapterTitle)
	return out
}

func normalizeWeReadChapterUID(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "0" {
		return ""
	}
	return trimmed
}

func mapGatewayNoteError(err error) error {
	if errors.Is(err, errGatewayRejected) || errors.Is(err, domainuser.ErrInvalidCredentialSecret) {
		return fmt.Errorf("%w: %w", domainnote.ErrExternalNoteCredentialRejected, err)
	}
	return fmt.Errorf("%w: %w", domainnote.ErrExternalNoteUpstreamUnavailable, err)
}
