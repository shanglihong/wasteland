package hottopic

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode"

	"github.com/shanglihong/wasteland/backend/src/utils"
)

const (
	defaultMaxPerCategory   = 8
	minDuplicateMatchRunes  = 10
	risingRankDeltaMin      = 2
	hotPersistentTopMaxRank = 2
)

var _ DomainService = (*domainService)(nil)

type domainService struct {
	store SnapshotStore
}

// NewDomainService 创建热点榜单领域服务实例，封装快照聚合、发布与仓储访问。
func NewDomainService(store SnapshotStore) DomainService {
	return &domainService{store: store}
}

func (s *domainService) requireStore() error {
	if s == nil || s.store == nil {
		return errors.New("hot topic snapshot store is not initialized")
	}
	return nil
}

// GetCurrentSnapshot 从仓储读取当前对外生效的热点快照。
func (s *domainService) GetCurrentSnapshot(ctx context.Context) (*Snapshot, error) {
	if err := s.requireStore(); err != nil {
		return nil, err
	}
	return s.store.GetCurrent(ctx)
}

// GetSourceCache 读取指定信源最近一次成功的抓取兜底数据。
func (s *domainService) GetSourceCache(ctx context.Context, sourceKey string) ([]RawTopic, error) {
	if err := s.requireStore(); err != nil {
		return nil, err
	}
	return s.store.GetSourceCache(ctx, sourceKey)
}

// SaveSourceCache 写入指定信源最近一次成功的抓取兜底数据。
func (s *domainService) SaveSourceCache(ctx context.Context, sourceKey string, topics []RawTopic, ttl time.Duration) error {
	if err := s.requireStore(); err != nil {
		return err
	}
	return s.store.SaveSourceCache(ctx, sourceKey, topics, ttl)
}

// PublishSnapshot 读取上一轮基准快照、聚合计算变化信号并持久化最新快照。
func (s *domainService) PublishSnapshot(
	ctx context.Context,
	now time.Time,
	batches []SourceBatch,
	maxPerCategory int,
	ttl time.Duration,
) (*Snapshot, error) {
	if err := s.requireStore(); err != nil {
		return nil, err
	}

	prev, err := s.store.GetCurrent(ctx)
	if err != nil {
		prev = nil
	}

	next := s.BuildSnapshot(utils.NowUTCOr(now), batches, prev, maxPerCategory)
	if len(next.Items) == 0 {
		return nil, ErrEmptySnapshot
	}

	if err := s.store.SaveSnapshots(ctx, next, prev, ttl); err != nil {
		return nil, err
	}
	return next, nil
}

type aggregatedEntry struct {
	item       TopicItem
	normTitle  string
	sourceHits map[string]struct{}
}

// BuildSnapshot 将多个信源的有序条目按分类轮询混排、标题去重，并与上一轮快照对比计算变化信号。
func (s *domainService) BuildSnapshot(
	now time.Time,
	batches []SourceBatch,
	prev *Snapshot,
	maxPerCategory int,
) *Snapshot {
	if maxPerCategory <= 0 {
		maxPerCategory = defaultMaxPerCategory
	}
	now = utils.NowUTCOr(now)

	categories := DefaultCategories()
	allItems := make([]TopicItem, 0, len(categories)*maxPerCategory)

	for _, cat := range categories {
		catBatches := filterBatchesByCategory(batches, cat.ID)
		entries := mergeCategoryBatches(catBatches, maxPerCategory)
		applyRanksAndSignals(entries, prev, cat.ID)
		for _, entry := range entries {
			allItems = append(allItems, entry.item)
		}
	}

	return &Snapshot{
		UpdatedAt:  now,
		Categories: categories,
		Items:      allItems,
	}
}

func filterBatchesByCategory(batches []SourceBatch, catID CategoryID) [][]RawTopic {
	result := make([][]RawTopic, 0, len(batches))
	for _, b := range batches {
		if b.CategoryID != catID {
			continue
		}
		valid := make([]RawTopic, 0, len(b.Topics))
		for _, t := range b.Topics {
			if t.CategoryID == "" {
				t.CategoryID = catID
			}
			if t.CategoryID == catID && t.IsValid() {
				valid = append(valid, t)
			}
		}
		if len(valid) > 0 {
			result = append(result, valid)
		}
	}
	return result
}

// mergeCategoryBatches 采用按源轮询穿插（Round-Robin）合并条目，并在合并阶段完成标题去重与跨源聚合。
func mergeCategoryBatches(sourceLists [][]RawTopic, limit int) []*aggregatedEntry {
	if len(sourceLists) == 0 || limit <= 0 {
		return nil
	}

	entries := make([]*aggregatedEntry, 0, limit)
	cursors := make([]int, len(sourceLists))

	for len(entries) < limit {
		progressed := false
		for i, list := range sourceLists {
			for cursors[i] < len(list) {
				raw := list[cursors[i]]
				cursors[i]++
				progressed = true

				norm := normalizeTitle(raw.Title)
				if norm == "" {
					continue
				}

				if dup := findDuplicateEntry(entries, norm); dup != nil {
					dup.sourceHits[strings.TrimSpace(raw.SourceKey)] = struct{}{}
					enrichEntry(dup, raw)
					// 被去重掉的条目不占用本次轮询名额，继续检查该源下一条。
					continue
				}

				entries = append(entries, newAggregatedEntry(raw, norm))
				break
			}
			if len(entries) >= limit {
				break
			}
		}
		if !progressed {
			break
		}
	}

	return entries
}

func normalizeOptionalTimePtr(ts *time.Time) *time.Time {
	if ts == nil || ts.IsZero() {
		return nil
	}
	utc := ts.UTC()
	return &utc
}

func newAggregatedEntry(raw RawTopic, normTitle string) *aggregatedEntry {
	sourceKey := strings.TrimSpace(raw.SourceKey)
	return &aggregatedEntry{
		item: TopicItem{
			ID:          sourceKey + ":" + strings.TrimSpace(raw.ExternalID),
			CategoryID:  raw.CategoryID,
			Title:       strings.TrimSpace(raw.Title),
			Source:      strings.TrimSpace(raw.SourceName),
			HeatLabel:   strings.TrimSpace(raw.HeatLabel),
			PublishedAt: normalizeOptionalTimePtr(raw.PublishedAt),
			Summary:     strings.TrimSpace(raw.Summary),
			URL:         strings.TrimSpace(raw.URL),
		},
		normTitle:  normTitle,
		sourceHits: map[string]struct{}{sourceKey: {}},
	}
}

func enrichEntry(existing *aggregatedEntry, incoming RawTopic) {
	if existing.item.Summary == "" {
		existing.item.Summary = strings.TrimSpace(incoming.Summary)
	}
	if existing.item.PublishedAt == nil {
		existing.item.PublishedAt = normalizeOptionalTimePtr(incoming.PublishedAt)
	}
	if existing.item.HeatLabel == "" {
		existing.item.HeatLabel = strings.TrimSpace(incoming.HeatLabel)
	}
}

func findDuplicateEntry(entries []*aggregatedEntry, norm string) *aggregatedEntry {
	for _, entry := range entries {
		if isSameTopicTitle(entry.normTitle, norm) {
			return entry
		}
	}
	return nil
}

func isSameTopicTitle(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	if a == b {
		return true
	}
	ra := []rune(a)
	rb := []rune(b)
	shorter, longer := a, b
	shorterLen := len(ra)
	if len(rb) < len(ra) {
		shorter, longer = b, a
		shorterLen = len(rb)
	}
	if shorterLen < minDuplicateMatchRunes {
		return false
	}
	return strings.Contains(longer, shorter)
}

type prevRankEntry struct {
	normTitle string
	rank      int
}

func applyRanksAndSignals(entries []*aggregatedEntry, prev *Snapshot, catID CategoryID) {
	prevRankByID := make(map[string]int)
	prevRankByNorm := make(map[string]int)
	var prevOrdered []prevRankEntry
	if prev != nil {
		for _, item := range prev.Items {
			if item.CategoryID != catID {
				continue
			}
			prevRankByID[item.ID] = item.Rank
			if norm := normalizeTitle(item.Title); norm != "" {
				if _, exists := prevRankByNorm[norm]; !exists {
					prevRankByNorm[norm] = item.Rank
					prevOrdered = append(prevOrdered, prevRankEntry{
						normTitle: norm,
						rank:      item.Rank,
					})
				}
			}
		}
	}

	hasPrev := len(prevRankByID) > 0

	for idx, entry := range entries {
		rank := idx + 1
		entry.item.Rank = rank

		prevRank, existed := lookupPrevRank(entry, prevRankByID, prevRankByNorm, prevOrdered)
		entry.item.Signal = resolveSignal(len(entry.sourceHits), rank, hasPrev, existed, prevRank)
	}
}

func lookupPrevRank(
	entry *aggregatedEntry,
	prevRankByID map[string]int,
	prevRankByNorm map[string]int,
	prevOrdered []prevRankEntry,
) (int, bool) {
	if r, ok := prevRankByID[entry.item.ID]; ok {
		return r, true
	}
	if r, ok := prevRankByNorm[entry.normTitle]; ok {
		return r, true
	}
	for _, prevEntry := range prevOrdered {
		if isSameTopicTitle(entry.normTitle, prevEntry.normTitle) {
			return prevEntry.rank, true
		}
	}
	return 0, false
}

func resolveSignal(sourceCount, rank int, hasPrev, existed bool, prevRank int) *Signal {
	if sourceCount >= 2 || (hasPrev && existed && rank <= hotPersistentTopMaxRank) {
		return &Signal{Type: SignalHot, Label: "沸"}
	}
	if hasPrev && existed && prevRank-rank >= risingRankDeltaMin {
		return &Signal{Type: SignalRising, Label: "飙升"}
	}
	if hasPrev && !existed {
		return &Signal{Type: SignalNew, Label: "新"}
	}
	return nil
}

// normalizeTitle 去除空白、标点符号及常见媒体前缀，仅保留用于话题比对的规范化字符。
func normalizeTitle(raw string) string {
	trimmed := strings.TrimSpace(raw)
	for _, prefix := range []string{"视频丨", "视频｜", "图文丨", "图集丨", "直播丨", "快讯丨", "热点丨"} {
		trimmed = strings.TrimPrefix(trimmed, prefix)
	}
	var b strings.Builder
	b.Grow(len(trimmed))
	for _, r := range strings.ToLower(trimmed) {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}
