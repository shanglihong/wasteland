package reading

import (
	"sort"
	"strings"
	"time"

	"github.com/shanglihong/wasteland/backend/src/utils"
)

const (
	defaultProgressAuthor           = "佚名"
	defaultProgressActiveWindowDays = 30
	defaultProgressMaxItems         = 5
	defaultProgressCandidateLimit   = 10
	maxProgressUserIDLen            = 64
)

// ProgressStatus 表示用户阅读进度快照的同步状态枚举。
type ProgressStatus string

const (
	// ProgressStatusOK 表示最近一次定时同步成功（Items 可为空切片，代表近 30 天暂无在读书）。
	ProgressStatusOK ProgressStatus = "ok"
	// ProgressStatusKeyInvalid 表示最近一次同步时微信读书官方网关拒绝了用户密钥。
	ProgressStatusKeyInvalid ProgressStatus = "key_invalid"
)

// IsValid 判断阅读进度快照状态枚举是否合法。
func (s ProgressStatus) IsValid() bool {
	switch s {
	case ProgressStatusOK, ProgressStatusKeyInvalid:
		return true
	default:
		return false
	}
}

// RawShelfBook 表示从微信读书书架同步接口（/shelf/sync）清洗后的原始电子书条目。
type RawShelfBook struct {
	BookID         string
	Title          string
	Author         string
	ReadUpdateTime time.Time
	FinishReading  bool
	Secret         bool
	URL            string
}

// Normalize 规整书架条目的文本空白与 UTC 时间，不改变语义状态。
func (b RawShelfBook) Normalize() RawShelfBook {
	return RawShelfBook{
		BookID:         strings.TrimSpace(b.BookID),
		Title:          strings.TrimSpace(b.Title),
		Author:         strings.TrimSpace(b.Author),
		ReadUpdateTime: utils.NormalizeUTC(b.ReadUpdateTime),
		FinishReading:  b.FinishReading,
		Secret:         b.Secret,
		URL:            strings.TrimSpace(b.URL),
	}
}

// IsActiveCandidate 判断单本书架记录是否满足进入在读候选集的条件：
// 必须具备非空 BookID/Title、非私密、未读完、有阅读记录且未超出活跃时间截止线。
func (b RawShelfBook) IsActiveCandidate(cutoff time.Time) bool {
	if strings.TrimSpace(b.BookID) == "" || strings.TrimSpace(b.Title) == "" {
		return false
	}
	if b.Secret || b.FinishReading {
		return false
	}
	if b.ReadUpdateTime.IsZero() {
		return false
	}
	return !b.ReadUpdateTime.UTC().Before(cutoff.UTC())
}

// RawShelfBooks 表示用户书架电子书列表的一等集合类型，内聚候选在读书籍的去重、窗口过滤、排序与截取行为。
// （使用命名切片定义而非 Go `=` 类型别名，以便直接挂载领域方法。）
type RawShelfBooks []RawShelfBook

// SelectCandidates 从书架集合中筛出活跃候选在读书籍：
// 规整去重（同 BookID 保留较新阅读时间）、排除私密与已读完及超出活跃窗口的书籍，
// 按最近阅读时间降序稳定排序并截取前 candidateLimit 本。
func (books RawShelfBooks) SelectCandidates(now time.Time, activeWindowDays int, candidateLimit int) RawShelfBooks {
	_, cutoff := resolveProgressWindow(now, activeWindowDays)
	if candidateLimit <= 0 {
		candidateLimit = defaultProgressCandidateLimit
	}

	deduped := make(map[string]RawShelfBook, len(books))
	for _, raw := range books {
		cleaned := raw.Normalize()
		if !cleaned.IsActiveCandidate(cutoff) {
			continue
		}
		if existing, exists := deduped[cleaned.BookID]; !exists || cleaned.ReadUpdateTime.After(existing.ReadUpdateTime) {
			deduped[cleaned.BookID] = cleaned
		}
	}

	if len(deduped) == 0 {
		return nil
	}

	candidates := make(RawShelfBooks, 0, len(deduped))
	for _, book := range deduped {
		candidates = append(candidates, book)
	}
	sort.Slice(candidates, func(i, j int) bool {
		if !candidates[i].ReadUpdateTime.Equal(candidates[j].ReadUpdateTime) {
			return candidates[i].ReadUpdateTime.After(candidates[j].ReadUpdateTime)
		}
		return candidates[i].BookID < candidates[j].BookID
	})

	if len(candidates) > candidateLimit {
		candidates = candidates[:candidateLimit]
	}
	return candidates
}

func resolveProgressWindow(now time.Time, activeWindowDays int) (time.Time, time.Time) {
	utcNow := utils.NowUTCOr(now)
	if activeWindowDays <= 0 {
		activeWindowDays = defaultProgressActiveWindowDays
	}
	return utcNow, utcNow.Add(-time.Duration(activeWindowDays) * 24 * time.Hour)
}

// RawBookProgress 表示从微信读书单书进度接口（/book/getprogress）解析的精确进度信息。
type RawBookProgress struct {
	BookID         string
	Progress       int
	UpdateTime     time.Time
	ReadingSeconds int
}

// IsInProgress 判断当前进度是否处于有效在读区间（1..99）。
func (p RawBookProgress) IsInProgress() bool {
	return p.Progress > 0 && p.Progress < 100
}

// LatestReadAt 结合书架兜底时间，返回较新的非零 UTC 阅读时间。
func (p RawBookProgress) LatestReadAt(fallback time.Time) time.Time {
	return utils.LatestTimeUTC(fallback, p.UpdateTime)
}

// ProgressItem 表示对外展示的单本当前在读书籍进度领域实体。
type ProgressItem struct {
	BookID     string
	Title      string
	Author     string
	Progress   int
	LastReadAt time.Time
	URL        string
}

// NewProgressItem 由单本候选书与精确进度合成合法的在读进度实体；不满足在读条件或超出活跃窗口时返回 false。
func NewProgressItem(book RawShelfBook, prog RawBookProgress, cutoff time.Time) (ProgressItem, bool) {
	normalized := book.Normalize()
	if normalized.BookID == "" || normalized.Title == "" || normalized.URL == "" || normalized.Secret || normalized.FinishReading {
		return ProgressItem{}, false
	}
	if !prog.IsInProgress() {
		return ProgressItem{}, false
	}

	lastReadAt := prog.LatestReadAt(normalized.ReadUpdateTime)
	if lastReadAt.IsZero() || lastReadAt.Before(cutoff.UTC()) {
		return ProgressItem{}, false
	}

	author := normalized.Author
	if author == "" {
		author = defaultProgressAuthor
	}

	item := ProgressItem{
		BookID:     normalized.BookID,
		Title:      normalized.Title,
		Author:     author,
		Progress:   prog.Progress,
		LastReadAt: lastReadAt,
		URL:        normalized.URL,
	}
	if err := item.Validate(); err != nil {
		return ProgressItem{}, false
	}
	return item, true
}

// Validate 校验单本在读进度条目的领域不变式。
func (i ProgressItem) Validate() error {
	if strings.TrimSpace(i.BookID) == "" || strings.TrimSpace(i.Title) == "" || strings.TrimSpace(i.URL) == "" {
		return ErrInvalidProgressSnapshot
	}
	if i.Progress <= 0 || i.Progress >= 100 {
		return ErrInvalidProgressSnapshot
	}
	if i.LastReadAt.IsZero() {
		return ErrInvalidProgressSnapshot
	}
	return nil
}

// ProgressSnapshot 表示按用户隔离持久化的个人阅读进度快照聚合。
type ProgressSnapshot struct {
	UserID    string
	Status    ProgressStatus
	UpdatedAt time.Time
	Items     []ProgressItem
}

// NewKeyInvalidProgressSnapshot 构造标识用户微信读书密钥已失效的进度快照聚合（不保留过期进度列表）。
func NewKeyInvalidProgressSnapshot(userID string, now time.Time) *ProgressSnapshot {
	return &ProgressSnapshot{
		UserID:    strings.TrimSpace(userID),
		Status:    ProgressStatusKeyInvalid,
		UpdatedAt: utils.NowUTCOr(now),
		Items:     []ProgressItem{},
	}
}

// IsKeyInvalid 判断当前快照是否处于微信读书密钥失效状态。
func (s *ProgressSnapshot) IsKeyInvalid() bool {
	return s != nil && s.Status == ProgressStatusKeyInvalid
}

// Validate 校验个人阅读进度快照的领域不变式。
func (s *ProgressSnapshot) Validate() error {
	if s == nil {
		return ErrInvalidProgressSnapshot
	}
	if strings.TrimSpace(s.UserID) == "" || !s.Status.IsValid() || s.UpdatedAt.IsZero() {
		return ErrInvalidProgressSnapshot
	}
	if s.IsKeyInvalid() {
		if len(s.Items) > 0 {
			return ErrInvalidProgressSnapshot
		}
		return nil
	}
	seen := make(map[string]struct{}, len(s.Items))
	for _, item := range s.Items {
		if err := item.Validate(); err != nil {
			return err
		}
		if _, dup := seen[item.BookID]; dup {
			return ErrInvalidProgressSnapshot
		}
		seen[item.BookID] = struct{}{}
	}
	return nil
}
