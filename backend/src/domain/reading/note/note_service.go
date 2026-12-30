package note

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/shanglihong/wasteland/backend/src/utils"
)

const (
	// DefaultNoteListLimit 碎片查询默认单页条数。
	DefaultNoteListLimit = 200
	// MaxNoteListLimit 碎片查询允许的最大单页条数。
	MaxNoteListLimit = 500
	// MaxNoteKeywordRunes 碎片搜索关键词最大字符数。
	MaxNoteKeywordRunes = 100
)

// NoteListFilter 表示通用碎片笔记查询与搜索的领域筛选条件。
type NoteListFilter struct {
	UserID        string
	BookID        string
	FolderID      string
	Types         []NoteType
	Keyword       string
	MindmapNodeID string
	Starred       *bool
	Resolved      *bool
	Done          *bool
	Limit         int
	Offset        int
}

// NoteListResult 表示通用碎片笔记查询结果（含匹配总数与当前页列表）。
type NoteListResult struct {
	Total int
	Items []Note
}

// CreateNoteInput 表示新增手工碎片笔记的领域入参。
type CreateNoteInput struct {
	FolderID    string
	HeadingID   string
	ConceptID   string
	Type        string
	Content     string
	SourceQuote string
	Location    string
	Answer      string
	EmotionMood string
}

// UpdateNotePatch 表示编辑碎片笔记的部分更新领域入参。
type UpdateNotePatch struct {
	FolderID    *string
	HeadingID   *string
	ConceptID   *string
	Type        *string
	Content     *string
	SourceQuote *string
	Location    *string
	Starred     *bool
	Answer      *string
	Resolved    *bool
	Done        *bool
	EmotionMood *string
}

// MoveNoteInput 表示挪动笔记位置及分组重排的领域入参。
type MoveNoteInput struct {
	FolderID     string
	HeadingID    string
	TargetNoteID string
	Position     string
}

type noteDomainService struct {
	repo NoteRepository
}

// NewNoteDomainService 创建单书碎片笔记领域服务实例。
func NewNoteDomainService(repo NoteRepository) NoteDomainService {
	return &noteDomainService{repo: repo}
}

// ListNotes 按条件检索当前用户的可见碎片笔记（支持单书、目录、类型、关键词、导图节点与状态组合过滤）。
func (s *noteDomainService) ListNotes(ctx context.Context, filter NoteListFilter) (NoteListResult, error) {
	if s == nil || s.repo == nil {
		return NoteListResult{}, ErrInvalidNote
	}
	filter.UserID = strings.TrimSpace(filter.UserID)
	filter.BookID = strings.TrimSpace(filter.BookID)
	filter.FolderID = strings.TrimSpace(filter.FolderID)
	filter.MindmapNodeID = strings.TrimSpace(filter.MindmapNodeID)
	filter.Keyword = strings.TrimSpace(filter.Keyword)
	if filter.UserID == "" {
		return NoteListResult{}, ErrInvalidNote
	}
	if utf8.RuneCountInString(filter.Keyword) > MaxNoteKeywordRunes || utils.HasControlRune(filter.Keyword) {
		return NoteListResult{}, ErrInvalidNote
	}
	if filter.Offset < 0 || filter.Limit < 0 || filter.Limit > MaxNoteListLimit {
		return NoteListResult{}, ErrInvalidNote
	}
	if filter.Limit == 0 {
		filter.Limit = DefaultNoteListLimit
	}
	if len(filter.Types) > 0 {
		validTypes := make([]NoteType, 0, len(filter.Types))
		seen := make(map[NoteType]struct{}, len(filter.Types))
		for _, rawType := range filter.Types {
			t, err := ValidateNoteType(string(rawType))
			if err != nil {
				return NoteListResult{}, err
			}
			if _, dup := seen[t]; !dup {
				seen[t] = struct{}{}
				validTypes = append(validTypes, t)
			}
		}
		filter.Types = validTypes
	}
	return s.repo.ListNotes(ctx, filter)
}

// LinkMindmapNode 将碎片笔记幂等挂载到指定思维导图节点。
func (s *noteDomainService) LinkMindmapNode(
	ctx context.Context,
	userID string,
	bookID string,
	noteID string,
	nodeID string,
	now time.Time,
) (*Note, error) {
	if s == nil || s.repo == nil {
		return nil, ErrInvalidNote
	}
	u := strings.TrimSpace(userID)
	b := strings.TrimSpace(bookID)
	n := strings.TrimSpace(noteID)
	node := strings.TrimSpace(nodeID)
	if u == "" || b == "" || n == "" || node == "" {
		return nil, ErrInvalidNote
	}
	return s.repo.LinkMindmapNode(ctx, u, b, n, node, utils.NowUTCOr(now))
}

// UnlinkMindmapNode 幂等取消碎片笔记与指定思维导图节点的挂载关联。
func (s *noteDomainService) UnlinkMindmapNode(
	ctx context.Context,
	userID string,
	bookID string,
	noteID string,
	nodeID string,
) (*Note, error) {
	if s == nil || s.repo == nil {
		return nil, ErrInvalidNote
	}
	u := strings.TrimSpace(userID)
	b := strings.TrimSpace(bookID)
	n := strings.TrimSpace(noteID)
	node := strings.TrimSpace(nodeID)
	if u == "" || b == "" || n == "" || node == "" {
		return nil, ErrInvalidNote
	}
	return s.repo.UnlinkMindmapNode(ctx, u, b, n, node)
}

// CreateNote 校验并创建手工碎片笔记（source = manual）。
func (s *noteDomainService) CreateNote(
	ctx context.Context,
	userID string,
	bookID string,
	input CreateNoteInput,
	now time.Time,
) (*Note, error) {
	if s == nil || s.repo == nil {
		return nil, ErrInvalidNote
	}
	trimmedUserID := strings.TrimSpace(userID)
	trimmedBookID := strings.TrimSpace(bookID)
	folderID := strings.TrimSpace(input.FolderID)
	if trimmedUserID == "" || trimmedBookID == "" || folderID == "" {
		return nil, ErrInvalidNote
	}

	noteType, err := ValidateNoteType(input.Type)
	if err != nil {
		return nil, err
	}
	content, err := validateRequiredNoteText(input.Content, MaxNoteContentRunes)
	if err != nil {
		return nil, err
	}

	var sourceQuote string
	if noteType != NoteTypeQuote {
		sourceQuote, err = validateOptionalNoteText(input.SourceQuote, MaxNoteQuoteRunes)
		if err != nil {
			return nil, err
		}
	}

	location, err := validateOptionalSingleLineText(input.Location, MaxNoteLocationRunes)
	if err != nil {
		return nil, err
	}

	var answer string
	var resolved bool
	if noteType == NoteTypeQuestion {
		answer, err = validateOptionalNoteText(input.Answer, MaxNoteAnswerRunes)
		if err != nil {
			return nil, err
		}
		resolved = answer != ""
	}

	emotionMood, err := ValidateEmotionMood(noteType, input.EmotionMood)
	if err != nil {
		return nil, err
	}

	noteID, err := utils.GenerateSnowflakeID()
	if err != nil {
		return nil, fmt.Errorf("generate note id: %w", err)
	}
	utcNow := utils.NowUTCOr(now)
	created := &Note{
		NoteID:      noteID,
		BookID:      trimmedBookID,
		UserID:      trimmedUserID,
		FolderID:    folderID,
		HeadingID:   strings.TrimSpace(input.HeadingID),
		ConceptID:   strings.TrimSpace(input.ConceptID),
		Type:        noteType,
		Content:     content,
		SourceQuote: sourceQuote,
		Location:    location,
		Source:      NoteSourceManual,
		Answer:      answer,
		Resolved:    resolved,
		EmotionMood: emotionMood,
		CreatedAt:   utcNow,
		UpdatedAt:   utcNow,
	}
	if err := s.repo.CreateNote(ctx, created); err != nil {
		return nil, err
	}
	return created, nil
}

// UpdateNote 按领域不变式部分更新碎片笔记（含标星、解答、已解、已践行与归属迁移）。
func (s *noteDomainService) UpdateNote(
	ctx context.Context,
	userID string,
	bookID string,
	noteID string,
	patch UpdateNotePatch,
	now time.Time,
) (*Note, error) {
	if s == nil || s.repo == nil {
		return nil, ErrInvalidNote
	}
	trimmedUserID := strings.TrimSpace(userID)
	trimmedBookID := strings.TrimSpace(bookID)
	trimmedNoteID := strings.TrimSpace(noteID)
	if trimmedUserID == "" || trimmedBookID == "" || trimmedNoteID == "" || patch.isEmpty() {
		return nil, ErrInvalidNote
	}

	utcNow := utils.NowUTCOr(now)
	return s.repo.UpdateNote(ctx, trimmedUserID, trimmedBookID, trimmedNoteID, func(existing *Note) error {
		if patch.FolderID != nil {
			nextFolderID := strings.TrimSpace(*patch.FolderID)
			if nextFolderID == "" {
				return ErrInvalidNote
			}
			if nextFolderID != existing.FolderID && patch.HeadingID == nil {
				existing.HeadingID = ""
			}
			existing.FolderID = nextFolderID
		}
		if patch.HeadingID != nil {
			existing.HeadingID = strings.TrimSpace(*patch.HeadingID)
		}
		if patch.ConceptID != nil {
			existing.ConceptID = strings.TrimSpace(*patch.ConceptID)
		}
		if patch.Type != nil {
			nextType, err := ValidateNoteType(*patch.Type)
			if err != nil {
				return err
			}
			existing.Type = nextType
		}
		if patch.Content != nil {
			content, err := validateRequiredNoteText(*patch.Content, MaxNoteContentRunes)
			if err != nil {
				return err
			}
			existing.Content = content
		}
		if patch.SourceQuote != nil {
			quote, err := validateOptionalNoteText(*patch.SourceQuote, MaxNoteQuoteRunes)
			if err != nil {
				return err
			}
			existing.SourceQuote = quote
		}
		if existing.Type == NoteTypeQuote {
			existing.SourceQuote = ""
		}
		if patch.Location != nil {
			location, err := validateOptionalSingleLineText(*patch.Location, MaxNoteLocationRunes)
			if err != nil {
				return err
			}
			existing.Location = location
		}
		if patch.Starred != nil {
			existing.Starred = *patch.Starred
		}
		if patch.Answer != nil {
			answer, err := validateOptionalNoteText(*patch.Answer, MaxNoteAnswerRunes)
			if err != nil {
				return err
			}
			existing.Answer = answer
			if existing.Type == NoteTypeQuestion && answer != "" && patch.Resolved == nil {
				existing.Resolved = true
			}
		}
		if patch.Resolved != nil {
			existing.Resolved = *patch.Resolved
		}
		if patch.Done != nil {
			existing.Done = *patch.Done
		}
		if patch.EmotionMood != nil {
			mood, err := ValidateEmotionMood(existing.Type, *patch.EmotionMood)
			if err != nil {
				return err
			}
			existing.EmotionMood = mood
		} else if existing.Type != NoteTypeEmotion {
			existing.EmotionMood = ""
		}

		existing.UpdatedAt = utcNow
		return nil
	})
}

// DeleteNote 软删除碎片笔记（保留墓碑防止外部同步复活）。
func (s *noteDomainService) DeleteNote(
	ctx context.Context,
	userID string,
	bookID string,
	noteID string,
	now time.Time,
) error {
	if s == nil || s.repo == nil {
		return ErrInvalidNote
	}
	trimmedUserID := strings.TrimSpace(userID)
	trimmedBookID := strings.TrimSpace(bookID)
	trimmedNoteID := strings.TrimSpace(noteID)
	if trimmedUserID == "" || trimmedBookID == "" || trimmedNoteID == "" {
		return ErrInvalidNote
	}
	return s.repo.SoftDeleteNote(ctx, trimmedUserID, trimmedBookID, trimmedNoteID, utils.NowUTCOr(now))
}

// MoveNote 挪动碎片笔记到目标目录/小节并重排目标分组顺序。
func (s *noteDomainService) MoveNote(
	ctx context.Context,
	userID string,
	bookID string,
	noteID string,
	input MoveNoteInput,
	now time.Time,
) (*Note, error) {
	if s == nil || s.repo == nil {
		return nil, ErrInvalidNote
	}
	trimmedUserID := strings.TrimSpace(userID)
	trimmedBookID := strings.TrimSpace(bookID)
	trimmedNoteID := strings.TrimSpace(noteID)
	if trimmedUserID == "" || trimmedBookID == "" || trimmedNoteID == "" {
		return nil, ErrInvalidNote
	}

	targetFolderID := strings.TrimSpace(input.FolderID)
	targetHeadingID := strings.TrimSpace(input.HeadingID)
	targetNoteID := strings.TrimSpace(input.TargetNoteID)
	position := strings.ToLower(strings.TrimSpace(input.Position))
	switch position {
	case "":
		position = "after"
	case "before", "after":
	default:
		return nil, ErrInvalidNote
	}
	if targetNoteID == trimmedNoteID {
		targetNoteID = ""
	}

	return s.repo.MoveNote(
		ctx,
		trimmedUserID,
		trimmedBookID,
		trimmedNoteID,
		targetFolderID,
		targetHeadingID,
		targetNoteID,
		position,
		utils.NowUTCOr(now),
	)
}

func (p UpdateNotePatch) isEmpty() bool {
	return p.FolderID == nil &&
		p.HeadingID == nil &&
		p.ConceptID == nil &&
		p.Type == nil &&
		p.Content == nil &&
		p.SourceQuote == nil &&
		p.Location == nil &&
		p.Starred == nil &&
		p.Answer == nil &&
		p.Resolved == nil &&
		p.Done == nil &&
		p.EmotionMood == nil
}

func validateRequiredNoteText(raw string, maxRunes int) (string, error) {
	trimmed := strings.TrimSpace(raw)
	n := utf8.RuneCountInString(trimmed)
	if n == 0 || n > maxRunes || hasDisallowedMultilineControlRune(trimmed) {
		return "", ErrInvalidNote
	}
	return trimmed, nil
}

func validateOptionalNoteText(raw string, maxRunes int) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if utf8.RuneCountInString(trimmed) > maxRunes || hasDisallowedMultilineControlRune(trimmed) {
		return "", ErrInvalidNote
	}
	return trimmed, nil
}

func hasDisallowedMultilineControlRune(s string) bool {
	for _, r := range s {
		if unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t' {
			return true
		}
	}
	return false
}

func validateOptionalSingleLineText(raw string, maxRunes int) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if utf8.RuneCountInString(trimmed) > maxRunes || utils.HasControlRune(trimmed) {
		return "", ErrInvalidNote
	}
	return trimmed, nil
}
