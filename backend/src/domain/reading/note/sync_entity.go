package note

import (
	"cmp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/shanglihong/wasteland/backend/src/utils"
)

const (
	// MaxFolderNameRunes 碎片目录名称最大字符数。
	MaxFolderNameRunes = 40
	// MaxHeadingTitleRunes 目录小节标题最大字符数。
	MaxHeadingTitleRunes = 60
	// MaxNoteContentRunes 碎片正文最大字符数。
	MaxNoteContentRunes = 2000
	// MaxNoteQuoteRunes 碎片原文摘录最大字符数。
	MaxNoteQuoteRunes = 2000
	// MaxNoteAnswerRunes 疑问解答最大字符数。
	MaxNoteAnswerRunes = 1000
	// MaxNoteLocationRunes 碎片位置描述最大字符数。
	MaxNoteLocationRunes = 128

	// DefaultWeReadFolderName 微信读书缺失章节名时的默认兜底目录名。
	DefaultWeReadFolderName = "微信读书摘录"
	// DefaultWeReadChapterRef 微信读书缺失章节标识时的默认章节唯一标识。
	DefaultWeReadChapterRef = "weread:default"
)

// NoteType 定义碎片笔记 7 类语义枚举。
type NoteType string

const (
	NoteTypeQuote       NoteType = "quote"
	NoteTypeStory       NoteType = "story"
	NoteTypeAssociation NoteType = "association"
	NoteTypeQuestion    NoteType = "question"
	NoteTypeInsight     NoteType = "insight"
	NoteTypeEmotion     NoteType = "emotion"
	NoteTypeAction      NoteType = "action"
)

// NoteSource 定义碎片笔记来源枚举。
type NoteSource string

const (
	NoteSourceManual     NoteSource = "manual"
	NoteSourceWeReadSync NoteSource = "weread_sync"
)

// APISourceName 返回对外 API 展示的外部导入源短标识（如 weread）。
func (s NoteSource) APISourceName() string {
	switch s {
	case NoteSourceWeReadSync:
		return "weread"
	default:
		return string(s)
	}
}

// DefaultFallbackFolderName 返回该外部导入源缺失章节名时的默认兜底目录名。
func (s NoteSource) DefaultFallbackFolderName() string {
	switch s {
	case NoteSourceWeReadSync:
		return DefaultWeReadFolderName
	default:
		return "外部摘录"
	}
}

// DefaultFallbackChapterRef 返回该外部导入源缺失章节标识时的默认章节引用标识。
func (s NoteSource) DefaultFallbackChapterRef() string {
	switch s {
	case NoteSourceWeReadSync:
		return DefaultWeReadChapterRef
	default:
		return string(s) + ":default"
	}
}

// ParseSyncSource 将 API 或书籍来源标识解析为标准外部同步来源枚举。
func ParseSyncSource(raw string) (NoteSource, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "weread", "weread_sync":
		return NoteSourceWeReadSync, nil
	default:
		return "", ErrUnsupportedNoteSource
	}
}

// ExternalNoteKind 定义外部源原始条目类型（划线 / 个人想法）。
type ExternalNoteKind string

const (
	ExternalNoteKindHighlight ExternalNoteKind = "highlight"
	ExternalNoteKindThought   ExternalNoteKind = "thought"
)

// ExternalBookChapter 表示外部读书源单书目录中的单个章节元数据（平台无关，按书维度共享）。
type ExternalBookChapter struct {
	ChapterID string
	Order     int
	Title     string
	Level     int
}

// RawExternalNote 表示外部导入源适配器标准化后的单条原始笔记。
type RawExternalNote struct {
	SourceRefID     string
	MergeChapterRef string
	ChapterRef      string
	ChapterTitle    string
	ChapterOrder    int
	HeadingRef      string
	HeadingTitle    string
	HeadingOrder    int
	RangeKey        string
	Kind            ExternalNoteKind
	QuoteText       string
	ThoughtText     string
	Location        string
	SourceURL       string
	CreatedAt       time.Time
}

// NoteFolder 表示书籍碎片目录领域实体。
type NoteFolder struct {
	ID               uint64
	FolderID         string
	BookID           string
	UserID           string
	Name             string
	SourceChapterRef string
	SortOrder        uint32
	NoteCount        int
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// ValidateNoteFolderName 校验并规整碎片目录名称（去空白后 1..40 字符，不含控制字符）。
func ValidateNoteFolderName(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	n := utf8.RuneCountInString(trimmed)
	if n == 0 || n > MaxFolderNameRunes || utils.HasControlRune(trimmed) {
		return "", ErrInvalidNoteFolder
	}
	return trimmed, nil
}

// ValidateNoteHeadingTitle 校验并规整小节标题名称（去空白后 1..60 字符，不含控制字符）。
func ValidateNoteHeadingTitle(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	n := utf8.RuneCountInString(trimmed)
	if n == 0 || n > MaxHeadingTitleRunes || utils.HasControlRune(trimmed) {
		return "", ErrInvalidNoteHeading
	}
	return trimmed, nil
}

// ValidateNoteType 校验碎片类型枚举。
func ValidateNoteType(raw string) (NoteType, error) {
	t := NoteType(strings.TrimSpace(raw))
	switch t {
	case NoteTypeQuote, NoteTypeStory, NoteTypeAssociation, NoteTypeQuestion, NoteTypeInsight, NoteTypeEmotion, NoteTypeAction:
		return t, nil
	default:
		return "", ErrInvalidNote
	}
}

// ValidateEmotionMood 校验情绪标签（仅 emotion 类型允许 joy/anger/sadness/delight 或空串，其他类型统一清空）。
func ValidateEmotionMood(noteType NoteType, raw string) (string, error) {
	if noteType != NoteTypeEmotion {
		return "", nil
	}
	mood := strings.TrimSpace(raw)
	switch mood {
	case "", "joy", "anger", "sadness", "delight":
		return mood, nil
	default:
		return "", ErrInvalidNote
	}
}

// NoteHeading 表示碎片目录内的一二级小节标题领域实体。
type NoteHeading struct {
	ID               uint64
	HeadingID        string
	FolderID         string
	BookID           string
	UserID           string
	Level            uint8
	ParentID         string
	Title            string
	SourceChapterRef string
	SortOrder        uint32
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// NoteGroupKey 标识碎片笔记在目录内的落位分组（folder_id + heading_id；heading_id 为空串表示章顶默认区）。
type NoteGroupKey struct {
	FolderID  string
	HeadingID string
}

// Note 表示书籍碎片笔记领域实体。
type Note struct {
	ID             uint64
	NoteID         string
	BookID         string
	UserID         string
	FolderID       string
	HeadingID      string
	ConceptID      string
	Type           NoteType
	Content        string
	SourceQuote    string
	Location       string
	Source         NoteSource
	SourceRefID    string
	SourceURL      string
	MindmapNodeIDs []string
	Starred        bool
	Answer         string
	Resolved       bool
	Done           bool
	EmotionMood    string
	SortOrder      uint32
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// NoteFolderContent 表示单个碎片目录的主体展示内容（目录元信息、一二级标题与可见碎片笔记）。
type NoteFolderContent struct {
	Folder   NoteFolder
	Headings []NoteHeading
	Notes    []Note
}

// SyncCandidate 表示经过同段合并与类型映射后的待同步笔记候选条目。
type SyncCandidate struct {
	SourceRefID  string
	ChapterRef   string
	ChapterTitle string
	ChapterOrder int
	HeadingRef   string
	HeadingTitle string
	HeadingOrder int
	Type         NoteType
	Content      string
	SourceQuote  string
	Location     string
	SourceURL    string
	CreatedAt    time.Time
}

// NoteSyncResult 表示单书增量同步执行结果摘要。
type NoteSyncResult struct {
	CreatedCount       int
	SkippedCount       int
	FolderCreatedCount int
	SyncedAt           time.Time
}

type defaultSyncNoteTransformer struct{}

// NewDefaultSyncNoteTransformer 返回通用外部笔记转换策略（同段合并 + 默认类型映射），
// 供微信读书及其他标准外部读书源默认共享。
func NewDefaultSyncNoteTransformer() SyncNoteTransformer {
	return defaultSyncNoteTransformer{}
}

func (defaultSyncNoteTransformer) Transform(_ NoteSource, rawNotes []RawExternalNote, fallbackURL string) []SyncCandidate {
	return BuildSyncCandidates(rawNotes, fallbackURL)
}

type paragraphKey struct {
	chapterRef string
	rangeKey   string
}

// BuildSyncCandidates 执行平台无关的同段合并、字段清洗与默认类型映射：
// - 同段划线 + 个人想法 -> 合并为 1 条 insight（跳过对应纯划线）；
// - 纯划线 -> quote；
// - 独立想法 -> insight。
func BuildSyncCandidates(rawNotes []RawExternalNote, fallbackURL string) []SyncCandidate {
	if len(rawNotes) == 0 {
		return nil
	}
	cleanFallbackURL := utils.SanitizeHTTPURL(fallbackURL, false)

	// 1. 收集所有有效个人想法覆盖的 (mergeChapterRef, rangeKey) 集合，用于抑制同段纯划线。
	// 优先使用原始子章节标识 MergeChapterRef，避免同一一级章节下不同子章节相同 range 误合并。
	thoughtParagraphs := make(map[paragraphKey]struct{})
	for _, raw := range rawNotes {
		if raw.Kind != ExternalNoteKindThought {
			continue
		}
		if strings.TrimSpace(raw.SourceRefID) == "" || strings.TrimSpace(raw.ThoughtText) == "" {
			continue
		}
		mergeRef := utils.FirstNonEmpty(raw.MergeChapterRef, raw.ChapterRef)
		rKey := strings.TrimSpace(raw.RangeKey)
		if mergeRef != "" && rKey != "" {
			thoughtParagraphs[paragraphKey{chapterRef: mergeRef, rangeKey: rKey}] = struct{}{}
		}
	}

	// 2. 逐条映射、清洗并按 sourceRefID 去重。
	seenRefs := make(map[string]struct{}, len(rawNotes))
	candidates := make([]SyncCandidate, 0, len(rawNotes))
	for _, raw := range rawNotes {
		refID := strings.TrimSpace(raw.SourceRefID)
		if refID == "" {
			continue
		}
		if _, dup := seenRefs[refID]; dup {
			continue
		}

		cRef := strings.TrimSpace(raw.ChapterRef)
		mergeRef := utils.FirstNonEmpty(raw.MergeChapterRef, cRef)
		rKey := strings.TrimSpace(raw.RangeKey)
		quoteText := strings.TrimSpace(raw.QuoteText)
		thoughtText := strings.TrimSpace(raw.ThoughtText)

		var (
			noteType    NoteType
			content     string
			sourceQuote string
		)
		switch raw.Kind {
		case ExternalNoteKindThought:
			if thoughtText == "" {
				continue
			}
			noteType = NoteTypeInsight
			content = truncateRunes(thoughtText, MaxNoteContentRunes)
			sourceQuote = truncateRunes(quoteText, MaxNoteQuoteRunes)
		case ExternalNoteKindHighlight:
			if mergeRef != "" && rKey != "" {
				if _, merged := thoughtParagraphs[paragraphKey{chapterRef: mergeRef, rangeKey: rKey}]; merged {
					continue
				}
			}
			if quoteText == "" {
				continue
			}
			noteType = NoteTypeQuote
			content = truncateRunes(quoteText, MaxNoteContentRunes)
		default:
			continue
		}

		sourceURL := utils.SanitizeHTTPURL(raw.SourceURL, false)
		if sourceURL == "" {
			sourceURL = cleanFallbackURL
		}

		seenRefs[refID] = struct{}{}
		candidates = append(candidates, SyncCandidate{
			SourceRefID:  refID,
			ChapterRef:   cRef,
			ChapterTitle: truncateRunes(strings.TrimSpace(raw.ChapterTitle), MaxFolderNameRunes),
			ChapterOrder: raw.ChapterOrder,
			HeadingRef:   strings.TrimSpace(raw.HeadingRef),
			HeadingTitle: truncateRunes(strings.TrimSpace(raw.HeadingTitle), MaxHeadingTitleRunes),
			HeadingOrder: raw.HeadingOrder,
			Type:         noteType,
			Content:      content,
			SourceQuote:  sourceQuote,
			Location:     truncateRunes(strings.TrimSpace(raw.Location), MaxNoteLocationRunes),
			SourceURL:    sourceURL,
			CreatedAt:    utils.NormalizeUTC(raw.CreatedAt),
		})
	}

	// 3. 稳定排序：按一级章节顺序（<=0 排末尾）、二级小节顺序（0 排章顶在前）、创建时间、sourceRefID 升序。
	slices.SortStableFunc(candidates, func(a, b SyncCandidate) int {
		if c := cmp.Compare(normalizeChapterOrder(a.ChapterOrder), normalizeChapterOrder(b.ChapterOrder)); c != 0 {
			return c
		}
		if c := cmp.Compare(max(a.HeadingOrder, 0), max(b.HeadingOrder, 0)); c != 0 {
			return c
		}
		if !a.CreatedAt.Equal(b.CreatedAt) {
			if a.CreatedAt.Before(b.CreatedAt) {
				return -1
			}
			return 1
		}
		return cmp.Compare(a.SourceRefID, b.SourceRefID)
	})

	return candidates
}

func normalizeChapterOrder(order int) int {
	if order <= 0 {
		return 1<<30 - 1
	}
	return order
}

func truncateRunes(s string, maxRunes int) string {
	if maxRunes <= 0 || utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	runes := []rune(s)
	return string(runes[:maxRunes])
}
