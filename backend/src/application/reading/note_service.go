package reading

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/shanglihong/wasteland/backend/src/common/apperr"
	domainbook "github.com/shanglihong/wasteland/backend/src/domain/reading/book"
	domainnote "github.com/shanglihong/wasteland/backend/src/domain/reading/note"
	"github.com/shanglihong/wasteland/backend/src/utils"
)

// NoteService 定义面向驱动层的单书碎片笔记增删改与排序应用服务接口。
type NoteService interface {
	CreateNote(ctx context.Context, req CreateNoteRequest) (NoteItemDTO, error)
	UpdateNote(ctx context.Context, req UpdateNoteRequest) (NoteItemDTO, error)
	DeleteNote(ctx context.Context, req DeleteNoteRequest) (DeleteNoteResponse, error)
	MoveNote(ctx context.Context, req MoveNoteRequest) (NoteItemDTO, error)
}

type noteService struct {
	shelfDomain domainbook.ShelfDomainService
	noteDomain  domainnote.NoteDomainService
	logger      *slog.Logger
	now         func() time.Time
}

// NewNoteService 创建单书碎片笔记应用服务。
func NewNoteService(
	shelfDomain domainbook.ShelfDomainService,
	noteDomain domainnote.NoteDomainService,
	logger *slog.Logger,
) (NoteService, error) {
	if shelfDomain == nil || noteDomain == nil {
		return nil, errors.New("reading note service dependencies must not be nil")
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &noteService{
		shelfDomain: shelfDomain,
		noteDomain:  noteDomain,
		logger:      logger,
		now:         func() time.Time { return time.Now().UTC() },
	}, nil
}

// CreateNote 新增手工碎片笔记。
func (s *noteService) CreateNote(ctx context.Context, req CreateNoteRequest) (NoteItemDTO, error) {
	userID, bookID, err := requireOwnedReadingBook(ctx, s.shelfDomain, s.logger, req.BookID, "note")
	if err != nil {
		return NoteItemDTO{}, err
	}
	folderID := strings.TrimSpace(req.FolderID)
	headingID := strings.TrimSpace(req.HeadingID)
	conceptID := strings.TrimSpace(req.ConceptID)
	if !utils.IsStrictToken(folderID, maxNoteSyncIDLen) ||
		(headingID != "" && !utils.IsStrictToken(headingID, maxNoteSyncIDLen)) ||
		(conceptID != "" && !utils.IsStrictToken(conceptID, maxNoteSyncIDLen)) {
		return NoteItemDTO{}, apperr.Of(apperr.KindInvalidParams, nil)
	}

	created, err := s.noteDomain.CreateNote(ctx, userID, bookID, domainnote.CreateNoteInput{
		FolderID:    folderID,
		HeadingID:   headingID,
		ConceptID:   conceptID,
		Type:        req.Type,
		Content:     req.Content,
		SourceQuote: req.SourceQuote,
		Location:    req.Location,
		Answer:      req.Answer,
		EmotionMood: req.EmotionMood,
	}, s.now())
	if err != nil {
		return NoteItemDTO{}, s.mapNoteError(ctx, "create note", userID, bookID, "", err)
	}
	return toNoteItemDTO(*created), nil
}

// UpdateNote 部分更新碎片笔记（含编辑弹窗与卡片快捷操作）。
func (s *noteService) UpdateNote(ctx context.Context, req UpdateNoteRequest) (NoteItemDTO, error) {
	userID, bookID, err := requireOwnedReadingBook(ctx, s.shelfDomain, s.logger, req.BookID, "note")
	if err != nil {
		return NoteItemDTO{}, err
	}
	noteID := strings.TrimSpace(req.NoteID)
	if !utils.IsStrictToken(noteID, maxNoteSyncIDLen) {
		return NoteItemDTO{}, apperr.Of(apperr.KindInvalidParams, nil)
	}
	if req.FolderID != nil && !utils.IsStrictToken(strings.TrimSpace(*req.FolderID), maxNoteSyncIDLen) {
		return NoteItemDTO{}, apperr.Of(apperr.KindInvalidParams, nil)
	}
	if req.HeadingID != nil {
		if h := strings.TrimSpace(*req.HeadingID); h != "" && !utils.IsStrictToken(h, maxNoteSyncIDLen) {
			return NoteItemDTO{}, apperr.Of(apperr.KindInvalidParams, nil)
		}
	}
	if req.ConceptID != nil {
		if c := strings.TrimSpace(*req.ConceptID); c != "" && !utils.IsStrictToken(c, maxNoteSyncIDLen) {
			return NoteItemDTO{}, apperr.Of(apperr.KindInvalidParams, nil)
		}
	}

	updated, err := s.noteDomain.UpdateNote(ctx, userID, bookID, noteID, domainnote.UpdateNotePatch{
		FolderID:    req.FolderID,
		HeadingID:   req.HeadingID,
		ConceptID:   req.ConceptID,
		Type:        req.Type,
		Content:     req.Content,
		SourceQuote: req.SourceQuote,
		Location:    req.Location,
		Starred:     req.Starred,
		Answer:      req.Answer,
		Resolved:    req.Resolved,
		Done:        req.Done,
		EmotionMood: req.EmotionMood,
	}, s.now())
	if err != nil {
		return NoteItemDTO{}, s.mapNoteError(ctx, "update note", userID, bookID, noteID, err)
	}
	return toNoteItemDTO(*updated), nil
}

// DeleteNote 软删除碎片笔记。
func (s *noteService) DeleteNote(ctx context.Context, req DeleteNoteRequest) (DeleteNoteResponse, error) {
	userID, bookID, err := requireOwnedReadingBook(ctx, s.shelfDomain, s.logger, req.BookID, "note")
	if err != nil {
		return DeleteNoteResponse{}, err
	}
	noteID := strings.TrimSpace(req.NoteID)
	if !utils.IsStrictToken(noteID, maxNoteSyncIDLen) {
		return DeleteNoteResponse{}, apperr.Of(apperr.KindInvalidParams, nil)
	}

	if err := s.noteDomain.DeleteNote(ctx, userID, bookID, noteID, s.now()); err != nil {
		return DeleteNoteResponse{}, s.mapNoteError(ctx, "delete note", userID, bookID, noteID, err)
	}
	return DeleteNoteResponse{NoteID: noteID}, nil
}

// MoveNote 挪动碎片笔记位置并重排目标分组顺序。
func (s *noteService) MoveNote(ctx context.Context, req MoveNoteRequest) (NoteItemDTO, error) {
	userID, bookID, err := requireOwnedReadingBook(ctx, s.shelfDomain, s.logger, req.BookID, "note")
	if err != nil {
		return NoteItemDTO{}, err
	}
	noteID := strings.TrimSpace(req.NoteID)
	folderID := strings.TrimSpace(req.FolderID)
	headingID := strings.TrimSpace(req.HeadingID)
	targetNoteID := strings.TrimSpace(req.TargetNoteID)
	if !utils.IsStrictToken(noteID, maxNoteSyncIDLen) ||
		(folderID != "" && !utils.IsStrictToken(folderID, maxNoteSyncIDLen)) ||
		(headingID != "" && !utils.IsStrictToken(headingID, maxNoteSyncIDLen)) ||
		(targetNoteID != "" && !utils.IsStrictToken(targetNoteID, maxNoteSyncIDLen)) {
		return NoteItemDTO{}, apperr.Of(apperr.KindInvalidParams, nil)
	}

	moved, err := s.noteDomain.MoveNote(ctx, userID, bookID, noteID, domainnote.MoveNoteInput{
		FolderID:     folderID,
		HeadingID:    headingID,
		TargetNoteID: targetNoteID,
		Position:     req.Position,
	}, s.now())
	if err != nil {
		return NoteItemDTO{}, s.mapNoteError(ctx, "move note", userID, bookID, noteID, err)
	}
	return toNoteItemDTO(*moved), nil
}

func (s *noteService) mapNoteError(
	ctx context.Context,
	action string,
	userID string,
	bookID string,
	noteID string,
	err error,
) error {
	switch {
	case errors.Is(err, domainnote.ErrInvalidNote):
		return apperr.Of(apperr.KindInvalidParams, err)
	case errors.Is(err, domainnote.ErrNoteNotFound):
		return apperr.Of(apperr.KindReadingNoteNotFound, err)
	case errors.Is(err, domainnote.ErrNoteFolderNotFound):
		return apperr.Of(apperr.KindReadingNoteFolderNotFound, err)
	case errors.Is(err, domainnote.ErrNoteHeadingNotFound):
		return apperr.Of(apperr.KindReadingNoteHeadingNotFound, err)
	default:
		s.logger.ErrorContext(ctx, "failed to "+action,
			slog.String("user_id", userID),
			slog.String("book_id", bookID),
			slog.String("note_id", noteID),
			slog.String("error", err.Error()),
		)
		return apperr.Of(apperr.KindReadingShelfServiceFailed, err)
	}
}
