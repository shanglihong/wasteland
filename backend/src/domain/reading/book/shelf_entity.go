package book

import (
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/shanglihong/wasteland/backend/src/utils"
)

const (
	// DefaultBookAuthor 缺省作者展示兜底文案。
	DefaultBookAuthor = defaultProgressAuthor
	// MaxReadingGoalRunes 阅读目标/动机的最大字符数（按 Unicode 字符计数）。
	MaxReadingGoalRunes = 500
	// MaxShelfTagNameRunes 自定义书架标签名称的最大字符数（按 Unicode 字符计数）。
	MaxShelfTagNameRunes = 24
	// MaxShelfKeywordRunes 搜索关键词的最大字符数。
	MaxShelfKeywordRunes = 100
	// MaxShelfEntityIDLen 书籍/标签/来源 ID 的最大长度。
	MaxShelfEntityIDLen = 64
	// MaxBookTitleRunes 书名列最大字符数（对应 VARCHAR(255)）。
	MaxBookTitleRunes = 255
	// MaxBookAuthorRunes 作者列最大字符数（对应 VARCHAR(255)）。
	MaxBookAuthorRunes = 255
	// MaxBookGenreRunes 题材短标签列最大字符数（对应 VARCHAR(64)）。
	MaxBookGenreRunes = 64
	// MaxBookURLRunes 封面与外链列最大字符数（对应 VARCHAR(512)）。
	MaxBookURLRunes = 512
	// MaxBookTagIDs 单本书籍关联或单次筛选允许的最大标签数量。
	MaxBookTagIDs = 20
)

// ZeroLastReadAt 表示“尚未翻开阅读”的默认时间（Unix 零点 1970-01-01T00:00:00Z），避免数据库存 NULL。
var ZeroLastReadAt = time.Unix(0, 0).UTC()

// BookSource 表示书籍外部来源枚举。
type BookSource string

const (
	// BookSourceWeRead 表示来源于微信读书。
	BookSourceWeRead BookSource = "weread"
)

// IsValid 判断书籍来源枚举是否受支持。
func (s BookSource) IsValid() bool {
	return s == BookSourceWeRead
}

// ParseBookSource 解析并校验书籍来源字符串。
func ParseBookSource(raw string) (BookSource, bool) {
	src := BookSource(strings.ToLower(strings.TrimSpace(raw)))
	return src, src.IsValid()
}

// BookStatus 表示阅读状态枚举（同时用于微信读书侧状态与书架伴读状态）。
type BookStatus string

const (
	// BookStatusReading 表示在读。
	BookStatusReading BookStatus = "reading"
	// BookStatusFinished 表示已完成。
	BookStatusFinished BookStatus = "finished"
)

// IsValid 判断阅读状态枚举是否合法。
func (s BookStatus) IsValid() bool {
	switch s {
	case BookStatusReading, BookStatusFinished:
		return true
	default:
		return false
	}
}

// ParseBookStatus 解析并校验阅读状态字符串。
func ParseBookStatus(raw string) (BookStatus, bool) {
	status := BookStatus(strings.ToLower(strings.TrimSpace(raw)))
	return status, status.IsValid()
}

// NormalizeLastReadAt 将最近阅读时间规整为 UTC；零值或早于 Unix 零点时统一归为 ZeroLastReadAt。
func NormalizeLastReadAt(t time.Time) time.Time {
	if t.IsZero() {
		return ZeroLastReadAt
	}
	utc := t.UTC()
	if !utc.After(ZeroLastReadAt) {
		return ZeroLastReadAt
	}
	return utc
}

// IsZeroLastReadAt 判断时间是否代表“尚未翻开阅读”（零值或等于 Unix 零点）。
func IsZeroLastReadAt(t time.Time) bool {
	return t.IsZero() || !t.UTC().After(ZeroLastReadAt)
}

// ValidateReadingGoal 校验并规整阅读目标文本（必填，去空白后长度 1..500 字符）。
func ValidateReadingGoal(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	n := utf8.RuneCountInString(trimmed)
	if n == 0 || n > MaxReadingGoalRunes {
		return "", ErrInvalidShelfBook
	}
	return trimmed, nil
}

// ValidateShelfTagName 校验并规整书架标签名称（去空白后长度 1..24 字符，不含控制字符）。
func ValidateShelfTagName(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	n := utf8.RuneCountInString(trimmed)
	if n == 0 || n > MaxShelfTagNameRunes {
		return "", ErrInvalidShelfTag
	}
	for _, r := range trimmed {
		if unicode.IsControl(r) {
			return "", ErrInvalidShelfTag
		}
	}
	return trimmed, nil
}

// ShelfTag 表示用户自定义的书架标签实体。
type ShelfTag struct {
	ID        uint64
	TagID     string
	UserID    string
	Name      string
	BookCount int
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewShelfTag 构造并校验新的书架自定义标签实体。
func NewShelfTag(tagID, userID, name string, now time.Time) (*ShelfTag, error) {
	validName, err := ValidateShelfTagName(name)
	if err != nil {
		return nil, err
	}
	utcNow := utils.NowUTCOr(now)
	tag := &ShelfTag{
		TagID:     strings.TrimSpace(tagID),
		UserID:    strings.TrimSpace(userID),
		Name:      validName,
		CreatedAt: utcNow,
		UpdatedAt: utcNow,
	}
	if err := tag.Validate(); err != nil {
		return nil, err
	}
	return tag, nil
}

// Rename 校验并更新标签名称。
func (t *ShelfTag) Rename(newName string, now time.Time) error {
	if t == nil {
		return ErrInvalidShelfTag
	}
	validName, err := ValidateShelfTagName(newName)
	if err != nil {
		return err
	}
	t.Name = validName
	t.UpdatedAt = utils.NowUTCOr(now)
	return nil
}

// Validate 校验书架标签实体的领域不变式。
func (t *ShelfTag) Validate() error {
	if t == nil {
		return ErrInvalidShelfTag
	}
	if !utils.IsStrictToken(strings.TrimSpace(t.TagID), MaxShelfEntityIDLen) ||
		!utils.IsStrictToken(strings.TrimSpace(t.UserID), maxProgressUserIDLen) {
		return ErrInvalidShelfTag
	}
	if _, err := ValidateShelfTagName(t.Name); err != nil {
		return err
	}
	if t.BookCount < 0 || t.CreatedAt.IsZero() || t.UpdatedAt.IsZero() {
		return ErrInvalidShelfTag
	}
	return nil
}

// ShelfBook 表示用户书架中的单本书籍聚合实体。
type ShelfBook struct {
	ID            uint64
	BookID        string
	UserID        string
	Source        BookSource
	SourceBookID  string
	Title         string
	Author        string
	Cover         string
	Genre         string
	URL           string
	ReadingGoal   string
	Progress      int
	LastReadAt    time.Time
	SourceStatus  BookStatus
	ShelfStatus   BookStatus
	Tags          []ShelfTag
	FragmentCount int
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// NewShelfBookFromWeRead 由微信读书个人书架条目、必填阅读目标与可选单书精确进度构造新入架书籍实体。
// 初始 shelf_status 固定为 reading；source_status 根据 finishReading 与精确进度推导。
func NewShelfBookFromWeRead(
	bookID string,
	userID string,
	raw RawShelfBook,
	readingGoal string,
	initProgress *RawBookProgress,
	now time.Time,
) (*ShelfBook, error) {
	cleaned := raw.Normalize()
	if cleaned.Secret || cleaned.BookID == "" || cleaned.Title == "" || cleaned.URL == "" {
		return nil, ErrInvalidShelfBook
	}
	goal, err := ValidateReadingGoal(readingGoal)
	if err != nil {
		return nil, err
	}

	author := cleaned.Author
	if author == "" {
		author = DefaultBookAuthor
	}
	title := truncateRunes(cleaned.Title, MaxBookTitleRunes)
	author = truncateRunes(author, MaxBookAuthorRunes)
	genre := truncateRunes(cleaned.Genre, MaxBookGenreRunes)
	cover := cleaned.Cover
	if utf8.RuneCountInString(cover) > MaxBookURLRunes {
		cover = ""
	}
	bookURL := cleaned.URL
	if utf8.RuneCountInString(bookURL) > MaxBookURLRunes {
		bookURL = "https://weread.qq.com/"
	}

	progress := 0
	if cleaned.FinishReading {
		progress = 100
	}
	lastReadAt := NormalizeLastReadAt(cleaned.ReadUpdateTime)

	if initProgress != nil {
		if initProgress.Progress > 0 {
			progress = clampProgress(initProgress.Progress)
		}
		if latest := initProgress.LatestReadAt(cleaned.ReadUpdateTime); !latest.IsZero() {
			lastReadAt = NormalizeLastReadAt(latest)
		}
	}

	sourceStatus := BookStatusReading
	if cleaned.FinishReading || progress >= 100 {
		sourceStatus = BookStatusFinished
	}

	utcNow := utils.NowUTCOr(now)
	b := &ShelfBook{
		BookID:       strings.TrimSpace(bookID),
		UserID:       strings.TrimSpace(userID),
		Source:       BookSourceWeRead,
		SourceBookID: cleaned.BookID,
		Title:        title,
		Author:       author,
		Cover:        cover,
		Genre:        genre,
		URL:          bookURL,
		ReadingGoal:  goal,
		Progress:     progress,
		LastReadAt:   lastReadAt,
		SourceStatus: sourceStatus,
		ShelfStatus:  BookStatusReading,
		Tags:         []ShelfTag{},
		CreatedAt:    utcNow,
		UpdatedAt:    utcNow,
	}
	if err := b.Validate(); err != nil {
		return nil, err
	}
	return b, nil
}

// ChangeShelfStatus 独立切换书架伴读状态（允许在 Wasteland 自主标记完成或恢复在读，不受微信读书侧进度硬拦截）。
func (b *ShelfBook) ChangeShelfStatus(target BookStatus, now time.Time) error {
	if b == nil || !target.IsValid() {
		return ErrInvalidShelfBook
	}
	b.ShelfStatus = target
	b.UpdatedAt = utils.NowUTCOr(now)
	return nil
}

// UpdateReadingGoal 校验并更新书籍阅读目标/动机（必填，不允许清空）。
func (b *ShelfBook) UpdateReadingGoal(goal string, now time.Time) error {
	if b == nil {
		return ErrInvalidShelfBook
	}
	validGoal, err := ValidateReadingGoal(goal)
	if err != nil {
		return err
	}
	b.ReadingGoal = validGoal
	b.UpdatedAt = utils.NowUTCOr(now)
	return nil
}

// ApplyWeReadProgress 应用来自微信读书 /book/getprogress 的同步进度，返回用于落库的更新单元。
// 当微信读书返回空进度记录（progress == 0 且 updateTime 为零，如移出微信读书书架并清空记录）时返回 false，
// 保留原进度与阅读时间不被清零；且绝不自动修改 shelf_status。
func (b *ShelfBook) ApplyWeReadProgress(prog RawBookProgress, now time.Time) (ShelfBookProgressUpdate, bool) {
	if prog.Progress <= 0 && prog.UpdateTime.IsZero() {
		return ShelfBookProgressUpdate{}, false
	}

	nextProgress := clampProgress(prog.Progress)
	if nextProgress == 0 && b.Progress > 0 {
		nextProgress = b.Progress
	}

	currentLast := NormalizeLastReadAt(b.LastReadAt)
	nextLast := currentLast
	if !prog.UpdateTime.IsZero() {
		candidate := NormalizeLastReadAt(prog.UpdateTime)
		if candidate.After(nextLast) {
			nextLast = candidate
		}
	}

	nextSourceStatus := b.SourceStatus
	if nextProgress >= 100 {
		nextSourceStatus = BookStatusFinished
	}

	utcNow := utils.NowUTCOr(now)
	b.Progress = nextProgress
	b.LastReadAt = nextLast
	b.SourceStatus = nextSourceStatus
	b.UpdatedAt = utcNow

	return ShelfBookProgressUpdate{
		BookID:       b.BookID,
		Progress:     b.Progress,
		LastReadAt:   b.LastReadAt,
		SourceStatus: b.SourceStatus,
		UpdatedAt:    b.UpdatedAt,
	}, true
}

// Validate 校验书架书籍聚合实体的领域不变式。
func (b *ShelfBook) Validate() error {
	if b == nil {
		return ErrInvalidShelfBook
	}
	if !utils.IsStrictToken(strings.TrimSpace(b.BookID), MaxShelfEntityIDLen) ||
		!utils.IsStrictToken(strings.TrimSpace(b.UserID), maxProgressUserIDLen) ||
		!b.Source.IsValid() ||
		strings.TrimSpace(b.SourceBookID) == "" ||
		strings.TrimSpace(b.Title) == "" ||
		strings.TrimSpace(b.URL) == "" {
		return ErrInvalidShelfBook
	}
	if _, err := ValidateReadingGoal(b.ReadingGoal); err != nil {
		return err
	}
	if b.Progress < 0 || b.Progress > 100 {
		return ErrInvalidShelfBook
	}
	if !b.SourceStatus.IsValid() || !b.ShelfStatus.IsValid() {
		return ErrInvalidShelfBook
	}
	if b.LastReadAt.IsZero() || b.CreatedAt.IsZero() || b.UpdatedAt.IsZero() {
		return ErrInvalidShelfBook
	}
	return nil
}

// WeReadBookCandidate 表示面向选书弹窗展示的微信读书个人书架候选条目。
type WeReadBookCandidate struct {
	SourceBookID  string
	Title         string
	Author        string
	Cover         string
	Genre         string
	Progress      int
	FinishReading bool
	LastReadAt    time.Time
	URL           string
	InShelf       bool
}

// BuildCandidates 将微信读书个人书架原始列表清洗去重、过滤私密书、按可选关键词匹配并标记是否已入架。
// 选书阶段不穿透 /book/getprogress：已读完给 100，其余给 0；按最近阅读时间降序、同时间按 SourceBookID 升序排列。
func (books RawShelfBooks) BuildCandidates(keyword string, inShelfIDs map[string]struct{}) []WeReadBookCandidate {
	deduped := books.dedupeVisible()
	if len(deduped) == 0 {
		return []WeReadBookCandidate{}
	}

	needle := strings.ToLower(strings.TrimSpace(keyword))
	filtered := make([]RawShelfBook, 0, len(deduped))
	for _, b := range deduped {
		if needle != "" && !matchesShelfKeyword(b, needle) {
			continue
		}
		filtered = append(filtered, b)
	}

	sort.Slice(filtered, func(i, j int) bool {
		if !filtered[i].ReadUpdateTime.Equal(filtered[j].ReadUpdateTime) {
			return filtered[i].ReadUpdateTime.After(filtered[j].ReadUpdateTime)
		}
		return filtered[i].BookID < filtered[j].BookID
	})

	candidates := make([]WeReadBookCandidate, 0, len(filtered))
	for _, b := range filtered {
		author := b.Author
		if author == "" {
			author = DefaultBookAuthor
		}
		progress := 0
		if b.FinishReading {
			progress = 100
		}
		_, inShelf := inShelfIDs[b.BookID]
		candidates = append(candidates, WeReadBookCandidate{
			SourceBookID:  b.BookID,
			Title:         b.Title,
			Author:        author,
			Cover:         b.Cover,
			Genre:         b.Genre,
			Progress:      progress,
			FinishReading: b.FinishReading,
			LastReadAt:    b.ReadUpdateTime,
			URL:           b.URL,
			InShelf:       inShelf,
		})
	}
	return candidates
}

// FindVisibleByBookID 从个人微信读书书架集合中查找指定非私密书籍（同 BookID 取较新记录）。
func (books RawShelfBooks) FindVisibleByBookID(bookID string) (RawShelfBook, bool) {
	target := strings.TrimSpace(bookID)
	if target == "" {
		return RawShelfBook{}, false
	}
	deduped := books.dedupeVisible()
	found, ok := deduped[target]
	return found, ok
}

// SanitizeVisible 返回去重并过滤掉私密与异常条目的集合（用于写入 Redis 短缓存）。
func (books RawShelfBooks) SanitizeVisible() RawShelfBooks {
	deduped := books.dedupeVisible()
	if len(deduped) == 0 {
		return RawShelfBooks{}
	}
	out := make(RawShelfBooks, 0, len(deduped))
	for _, b := range deduped {
		out = append(out, b)
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].ReadUpdateTime.Equal(out[j].ReadUpdateTime) {
			return out[i].ReadUpdateTime.After(out[j].ReadUpdateTime)
		}
		return out[i].BookID < out[j].BookID
	})
	return out
}

func (books RawShelfBooks) dedupeVisible() map[string]RawShelfBook {
	deduped := make(map[string]RawShelfBook, len(books))
	for _, raw := range books {
		cleaned := raw.Normalize()
		if cleaned.BookID == "" || cleaned.Title == "" || cleaned.Secret {
			continue
		}
		if existing, exists := deduped[cleaned.BookID]; !exists || cleaned.ReadUpdateTime.After(existing.ReadUpdateTime) {
			deduped[cleaned.BookID] = cleaned
		}
	}
	return deduped
}

func matchesShelfKeyword(b RawShelfBook, lowerNeedle string) bool {
	return strings.Contains(strings.ToLower(b.Title), lowerNeedle) ||
		strings.Contains(strings.ToLower(b.Author), lowerNeedle) ||
		strings.Contains(strings.ToLower(b.Genre), lowerNeedle)
}

// ShelfBookFilter 定义书架书籍列表的查询筛选条件。
type ShelfBookFilter struct {
	UserID  string
	Status  BookStatus
	TagIDs  []string
	Keyword string
}

// ShelfStatusCounts 表示用户书架的全局状态分布计数。
type ShelfStatusCounts struct {
	All      int
	Reading  int
	Finished int
}

func clampProgress(p int) int {
	if p < 0 {
		return 0
	}
	if p > 100 {
		return 100
	}
	return p
}

func truncateRunes(raw string, maxRunes int) string {
	if maxRunes <= 0 || utf8.RuneCountInString(raw) <= maxRunes {
		return raw
	}
	return string([]rune(raw)[:maxRunes])
}
