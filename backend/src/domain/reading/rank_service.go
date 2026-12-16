package reading

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/shanglihong/wasteland/backend/src/utils"
)

const (
	defaultMaxPerCategory   = 8
	defaultBookAuthor       = "佚名"
	risingRankDeltaMin      = 2
	hotPersistentTopMaxRank = 2
	crossCategoryHotMinHits = 2
)

var _ RankDomainService = (*rankDomainService)(nil)

type rankDomainService struct {
	store RankSnapshotStore
}

// NewRankDomainService 创建阅读榜单领域服务实例，封装快照聚合、变更感知滚动与仓储访问。
func NewRankDomainService(store RankSnapshotStore) RankDomainService {
	return &rankDomainService{store: store}
}

func (s *rankDomainService) requireStore() error {
	if s == nil || s.store == nil {
		return errors.New("reading rank snapshot store is not initialized")
	}
	return nil
}

// GetCurrentSnapshot 从仓储读取当前对外生效的阅读榜单快照。
func (s *rankDomainService) GetCurrentSnapshot(ctx context.Context) (*RankSnapshot, error) {
	if err := s.requireStore(); err != nil {
		return nil, err
	}
	return s.store.GetCurrent(ctx)
}

// GetSourceCache 读取指定子榜最近一次成功的抓取兜底数据。
func (s *rankDomainService) GetSourceCache(ctx context.Context, categoryID RankCategoryID) ([]RawRankBook, error) {
	if err := s.requireStore(); err != nil {
		return nil, err
	}
	return s.store.GetSourceCache(ctx, categoryID)
}

// SaveSourceCache 写入指定子榜最近一次成功的抓取兜底数据。
func (s *rankDomainService) SaveSourceCache(ctx context.Context, categoryID RankCategoryID, books []RawRankBook, ttl time.Duration) error {
	if err := s.requireStore(); err != nil {
		return err
	}
	return s.store.SaveSourceCache(ctx, categoryID, books, ttl)
}

// PublishSnapshot 依据变更感知策略决定是否滚动 prev 基准快照，计算变化信号后持久化最新阅读榜单快照。
func (s *rankDomainService) PublishSnapshot(
	ctx context.Context,
	now time.Time,
	batches []RankBatch,
	maxPerCategory int,
	ttl time.Duration,
) (*RankSnapshot, bool, error) {
	if err := s.requireStore(); err != nil {
		return nil, false, err
	}

	utcNow := utils.NowUTCOr(now)
	preview := s.BuildSnapshot(utcNow, batches, nil, maxPerCategory)
	if len(preview.Items) == 0 {
		return nil, false, ErrEmptyRankSnapshot
	}

	current, err := s.store.GetCurrent(ctx)
	if err != nil {
		current = nil
	}

	var (
		next       *RankSnapshot
		savePrev   *RankSnapshot
		prevRolled bool
	)

	if current != nil && preview.HasSameDisplayOrder(current) {
		// 展示条目 BookID 序列未发生变化：继续以原 prev 为 diff 基准计算信号，
		// 若存在 prev 则原样写回以同步续期 TTL，避免连续多日无变化时 prev 提前过期。
		prev, prevErr := s.store.GetPrev(ctx)
		if prevErr != nil {
			prev = nil
		}
		if prev != nil {
			next = s.BuildSnapshot(utcNow, batches, prev, maxPerCategory)
			savePrev = prev
		} else {
			next = preview
		}
	} else if current != nil {
		// 榜单发生实际变化：以旧 current 作为 diff 基准，并将其滚存为 prev。
		next = s.BuildSnapshot(utcNow, batches, current, maxPerCategory)
		savePrev = current
		prevRolled = true
	} else {
		// 首次冷启动：无历史快照，仅保存 current。
		next = preview
	}

	if err := s.store.SaveSnapshots(ctx, next, savePrev, ttl); err != nil {
		return nil, false, err
	}
	return next, prevRolled, nil
}

// BuildSnapshot 将多个子榜的原始书籍条目按原站顺序去重、截断展示列表并保留全量排名索引，
// 再结合跨榜命中情况与上一版基准快照计算变化信号。
func (s *rankDomainService) BuildSnapshot(
	now time.Time,
	batches []RankBatch,
	prev *RankSnapshot,
	maxPerCategory int,
) *RankSnapshot {
	if maxPerCategory <= 0 {
		maxPerCategory = defaultMaxPerCategory
	}
	now = utils.NowUTCOr(now)

	categories := DefaultRankCategories()
	rankIndex := make(map[RankCategoryID]map[string]int, len(categories))
	itemsByCat := make(map[RankCategoryID][]RankItem, len(categories))
	bookCategoryHits := make(map[string]int)

	for _, cat := range categories {
		deduped := collectCategoryBooks(batches, cat.ID)
		if len(deduped) == 0 {
			continue
		}

		catIndex := make(map[string]int, len(deduped))
		displayLimit := min(len(deduped), maxPerCategory)
		displayItems := make([]RankItem, 0, displayLimit)

		for idx, book := range deduped {
			rank := idx + 1
			catIndex[book.BookID] = rank
			if idx < displayLimit {
				displayItems = append(displayItems, toRankItem(book, rank))
				bookCategoryHits[book.BookID]++
			}
		}

		rankIndex[cat.ID] = catIndex
		itemsByCat[cat.ID] = displayItems
	}

	allItems := make([]RankItem, 0, len(categories)*maxPerCategory)
	for _, cat := range categories {
		items := itemsByCat[cat.ID]
		if len(items) == 0 {
			continue
		}
		prevRanks := extractCategoryPrevRanks(prev, cat.ID)
		hasPrev := len(prevRanks) > 0

		for i := range items {
			prevRank, existed := prevRanks[items[i].BookID]
			items[i].Signal = resolveRankSignal(
				cat.ID,
				items[i].Rank,
				bookCategoryHits[items[i].BookID],
				hasPrev,
				existed,
				prevRank,
			)
		}
		allItems = append(allItems, items...)
	}

	return &RankSnapshot{
		UpdatedAt:  now,
		Categories: categories,
		Items:      allItems,
		RankIndex:  rankIndex,
	}
}

// collectCategoryBooks 收集指定分类下的有效书籍，严格保持原站顺序并按 BookID 去重。
func collectCategoryBooks(batches []RankBatch, catID RankCategoryID) []RawRankBook {
	seen := make(map[string]struct{})
	var result []RawRankBook

	for _, batch := range batches {
		if batch.CategoryID != catID {
			continue
		}
		for _, book := range batch.Books {
			if book.CategoryID == "" {
				book.CategoryID = catID
			}
			if book.CategoryID != catID {
				continue
			}
			book.BookID = strings.TrimSpace(book.BookID)
			book.Title = strings.TrimSpace(book.Title)
			book.Author = strings.TrimSpace(book.Author)
			if book.Author == "" {
				book.Author = defaultBookAuthor
			}
			book.Cover = strings.TrimSpace(book.Cover)
			book.Genre = strings.TrimSpace(book.Genre)
			book.RatingLabel = strings.TrimSpace(book.RatingLabel)
			book.Summary = strings.TrimSpace(book.Summary)
			book.URL = strings.TrimSpace(book.URL)

			if !book.IsValid() {
				continue
			}
			if _, exists := seen[book.BookID]; exists {
				continue
			}
			seen[book.BookID] = struct{}{}
			result = append(result, book)
		}
	}
	return result
}

func toRankItem(book RawRankBook, rank int) RankItem {
	return RankItem{
		ID:          string(book.CategoryID) + ":" + book.BookID,
		BookID:      book.BookID,
		CategoryID:  book.CategoryID,
		Rank:        rank,
		Title:       book.Title,
		Author:      book.Author,
		Cover:       book.Cover,
		Genre:       book.Genre,
		RatingLabel: book.RatingLabel,
		Summary:     book.Summary,
		URL:         book.URL,
	}
}

// extractCategoryPrevRanks 提取上一版基准快照中指定分类的排名索引。
// 优先使用完整的 RankIndex（覆盖 Top 20），缺失时回退读取 prev.Items。
func extractCategoryPrevRanks(prev *RankSnapshot, catID RankCategoryID) map[string]int {
	if prev == nil {
		return nil
	}
	if idxMap := prev.RankIndex[catID]; len(idxMap) > 0 {
		return idxMap
	}
	var fallback map[string]int
	for _, item := range prev.Items {
		if item.CategoryID != catID || strings.TrimSpace(item.BookID) == "" || item.Rank <= 0 {
			continue
		}
		if fallback == nil {
			fallback = make(map[string]int)
		}
		if _, exists := fallback[item.BookID]; !exists {
			fallback[item.BookID] = item.Rank
		}
	}
	return fallback
}

// resolveRankSignal 按优先级 rising > new > hot 计算单条阅读榜单的变化信号。
func resolveRankSignal(
	catID RankCategoryID,
	rank int,
	categoryHits int,
	hasPrev bool,
	existed bool,
	prevRank int,
) *RankSignal {
	if hasPrev && existed && prevRank-rank >= risingRankDeltaMin {
		return &RankSignal{
			Type:  RankSignalRising,
			Label: strconv.Itoa(prevRank - rank),
		}
	}
	if hasPrev && !existed {
		label := "新"
		if catID == RankCategoryNewBooks {
			label = "新上榜"
		}
		return &RankSignal{
			Type:  RankSignalNew,
			Label: label,
		}
	}
	if categoryHits >= crossCategoryHotMinHits || (hasPrev && existed && rank <= hotPersistentTopMaxRank) {
		return &RankSignal{
			Type:  RankSignalHot,
			Label: "热",
		}
	}
	return nil
}
