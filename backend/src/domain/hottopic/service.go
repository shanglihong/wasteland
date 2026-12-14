package hottopic

import (
	"strings"
	"time"
	"unicode"
)

const (
	defaultMaxPerCategory   = 8
	minDuplicateMatchRunes  = 10
	risingRankDeltaMin      = 2
	hotPersistentTopMaxRank = 2
)

var _ DomainService = (*domainService)(nil)

type domainService struct{}

// NewDomainService 创建热点榜单领域服务实例。
func NewDomainService() DomainService {
	return &domainService{}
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
	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}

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

func newAggregatedEntry(raw RawTopic, normTitle string) *aggregatedEntry {
	var publishedAt *time.Time
	if raw.PublishedAt != nil && !raw.PublishedAt.IsZero() {
		utc := raw.PublishedAt.UTC()
		publishedAt = &utc
	}
	return &aggregatedEntry{
		item: TopicItem{
			ID:          strings.TrimSpace(raw.SourceKey) + ":" + strings.TrimSpace(raw.ExternalID),
			CategoryID:  raw.CategoryID,
			Title:       strings.TrimSpace(raw.Title),
			Source:      strings.TrimSpace(raw.SourceName),
			HeatLabel:   strings.TrimSpace(raw.HeatLabel),
			PublishedAt: publishedAt,
			Summary:     strings.TrimSpace(raw.Summary),
			URL:         strings.TrimSpace(raw.URL),
		},
		normTitle: normTitle,
		sourceHits: map[string]struct{}{
			strings.TrimSpace(raw.SourceKey): {},
		},
	}
}

func enrichEntry(existing *aggregatedEntry, incoming RawTopic) {
	if existing.item.Summary == "" && strings.TrimSpace(incoming.Summary) != "" {
		existing.item.Summary = strings.TrimSpace(incoming.Summary)
	}
	if existing.item.PublishedAt == nil && incoming.PublishedAt != nil && !incoming.PublishedAt.IsZero() {
		utc := incoming.PublishedAt.UTC()
		existing.item.PublishedAt = &utc
	}
	if existing.item.HeatLabel == "" && strings.TrimSpace(incoming.HeatLabel) != "" {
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
