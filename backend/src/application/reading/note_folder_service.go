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

// NoteFolderService 定义面向驱动层的单书碎片目录及小节标题管理应用服务接口。
type NoteFolderService interface {
	ListFolders(ctx context.Context, req ListNoteFoldersRequest) (ListNoteFoldersResponse, error)
	GetFolderContent(ctx context.Context, req GetNoteFolderContentRequest) (NoteFolderContentResponse, error)
	CreateFolder(ctx context.Context, req CreateNoteFolderRequest) (NoteFolderDTO, error)
	RenameFolder(ctx context.Context, req RenameNoteFolderRequest) (NoteFolderDTO, error)
	DeleteFolder(ctx context.Context, req DeleteNoteFolderRequest) (DeleteNoteFolderResponse, error)
	CreateHeading(ctx context.Context, req CreateNoteHeadingRequest) (NoteHeadingDTO, error)
	RenameHeading(ctx context.Context, req RenameNoteHeadingRequest) (NoteHeadingDTO, error)
	DeleteHeading(ctx context.Context, req DeleteNoteHeadingRequest) (DeleteNoteHeadingResponse, error)
}

type noteFolderService struct {
	shelfDomain  domainbook.ShelfDomainService
	folderDomain domainnote.NoteFolderDomainService
	logger       *slog.Logger
	now          func() time.Time
}

// NewNoteFolderService 创建单书碎片目录应用服务。
func NewNoteFolderService(
	shelfDomain domainbook.ShelfDomainService,
	folderDomain domainnote.NoteFolderDomainService,
	logger *slog.Logger,
) (NoteFolderService, error) {
	if shelfDomain == nil || folderDomain == nil {
		return nil, errors.New("reading note folder service dependencies must not be nil")
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &noteFolderService{
		shelfDomain:  shelfDomain,
		folderDomain: folderDomain,
		logger:       logger,
		now:          func() time.Time { return time.Now().UTC() },
	}, nil
}

// ListFolders 查询指定书籍的全部碎片目录及其可见笔记数量。
func (s *noteFolderService) ListFolders(ctx context.Context, req ListNoteFoldersRequest) (ListNoteFoldersResponse, error) {
	userID, bookID, err := requireOwnedReadingBook(ctx, s.shelfDomain, s.logger, req.BookID, "note folder")
	if err != nil {
		return ListNoteFoldersResponse{}, err
	}

	folders, err := s.folderDomain.ListFolders(ctx, userID, bookID)
	if err != nil {
		return ListNoteFoldersResponse{}, s.mapFolderError(ctx, "list note folders", userID, bookID, "", err)
	}

	items := make([]NoteFolderDTO, 0, len(folders))
	for _, f := range folders {
		items = append(items, toNoteFolderDTO(f))
	}
	return ListNoteFoldersResponse{Items: items}, nil
}

// GetFolderContent 查询单个碎片目录的主体内容（目录元信息、一二级小节标题与未软删碎片笔记）。
func (s *noteFolderService) GetFolderContent(
	ctx context.Context,
	req GetNoteFolderContentRequest,
) (NoteFolderContentResponse, error) {
	userID, bookID, err := requireOwnedReadingBook(ctx, s.shelfDomain, s.logger, req.BookID, "note folder")
	if err != nil {
		return NoteFolderContentResponse{}, err
	}
	folderID := strings.TrimSpace(req.FolderID)
	if !utils.IsStrictToken(folderID, maxNoteSyncIDLen) {
		return NoteFolderContentResponse{}, apperr.Of(apperr.KindInvalidParams, nil)
	}

	content, err := s.folderDomain.GetFolderContent(ctx, userID, bookID, folderID)
	if err != nil {
		return NoteFolderContentResponse{}, s.mapFolderError(ctx, "get note folder content", userID, bookID, folderID, err)
	}

	headings := make([]NoteHeadingDTO, 0, len(content.Headings))
	for _, h := range content.Headings {
		headings = append(headings, toNoteHeadingDTO(h))
	}

	notes := make([]NoteItemDTO, 0, len(content.Notes))
	for _, n := range content.Notes {
		notes = append(notes, toNoteItemDTO(n))
	}

	return NoteFolderContentResponse{
		Folder:   toNoteFolderDTO(content.Folder),
		Headings: headings,
		Notes:    notes,
	}, nil
}

// CreateFolder 为指定书籍创建新的手动碎片目录。
func (s *noteFolderService) CreateFolder(ctx context.Context, req CreateNoteFolderRequest) (NoteFolderDTO, error) {
	userID, bookID, err := requireOwnedReadingBook(ctx, s.shelfDomain, s.logger, req.BookID, "note folder")
	if err != nil {
		return NoteFolderDTO{}, err
	}

	created, err := s.folderDomain.CreateFolder(ctx, userID, bookID, req.Name, s.now())
	if err != nil {
		return NoteFolderDTO{}, s.mapFolderError(ctx, "create note folder", userID, bookID, "", err)
	}
	return toNoteFolderDTO(*created), nil
}

// RenameFolder 重命名指定书籍的碎片目录。
func (s *noteFolderService) RenameFolder(ctx context.Context, req RenameNoteFolderRequest) (NoteFolderDTO, error) {
	userID, bookID, err := requireOwnedReadingBook(ctx, s.shelfDomain, s.logger, req.BookID, "note folder")
	if err != nil {
		return NoteFolderDTO{}, err
	}
	folderID := strings.TrimSpace(req.FolderID)
	if !utils.IsStrictToken(folderID, maxNoteSyncIDLen) {
		return NoteFolderDTO{}, apperr.Of(apperr.KindInvalidParams, nil)
	}

	updated, err := s.folderDomain.RenameFolder(ctx, userID, bookID, folderID, req.Name, s.now())
	if err != nil {
		return NoteFolderDTO{}, s.mapFolderError(ctx, "rename note folder", userID, bookID, folderID, err)
	}
	return toNoteFolderDTO(*updated), nil
}

// DeleteFolder 删除空碎片目录（存在可见笔记时返回 409 READING_NOTE_FOLDER_NOT_EMPTY）。
func (s *noteFolderService) DeleteFolder(ctx context.Context, req DeleteNoteFolderRequest) (DeleteNoteFolderResponse, error) {
	userID, bookID, err := requireOwnedReadingBook(ctx, s.shelfDomain, s.logger, req.BookID, "note folder")
	if err != nil {
		return DeleteNoteFolderResponse{}, err
	}
	folderID := strings.TrimSpace(req.FolderID)
	if !utils.IsStrictToken(folderID, maxNoteSyncIDLen) {
		return DeleteNoteFolderResponse{}, apperr.Of(apperr.KindInvalidParams, nil)
	}

	if err := s.folderDomain.DeleteFolder(ctx, userID, bookID, folderID); err != nil {
		return DeleteNoteFolderResponse{}, s.mapFolderError(ctx, "delete note folder", userID, bookID, folderID, err)
	}
	return DeleteNoteFolderResponse{FolderID: folderID}, nil
}

// CreateHeading 在指定碎片目录下新增一级或二级小节标题。
func (s *noteFolderService) CreateHeading(ctx context.Context, req CreateNoteHeadingRequest) (NoteHeadingDTO, error) {
	userID, bookID, err := requireOwnedReadingBook(ctx, s.shelfDomain, s.logger, req.BookID, "note heading")
	if err != nil {
		return NoteHeadingDTO{}, err
	}
	folderID := strings.TrimSpace(req.FolderID)
	if !utils.IsStrictToken(folderID, maxNoteSyncIDLen) {
		return NoteHeadingDTO{}, apperr.Of(apperr.KindInvalidParams, nil)
	}
	parentID := strings.TrimSpace(req.ParentID)
	if parentID != "" && !utils.IsStrictToken(parentID, maxNoteSyncIDLen) {
		return NoteHeadingDTO{}, apperr.Of(apperr.KindInvalidParams, nil)
	}

	created, err := s.folderDomain.CreateHeading(ctx, userID, bookID, folderID, req.Level, parentID, req.Title, s.now())
	if err != nil {
		return NoteHeadingDTO{}, s.mapFolderError(ctx, "create note heading", userID, bookID, folderID, err)
	}
	return toNoteHeadingDTO(*created), nil
}

// RenameHeading 重命名指定碎片目录内的小节标题。
func (s *noteFolderService) RenameHeading(ctx context.Context, req RenameNoteHeadingRequest) (NoteHeadingDTO, error) {
	userID, bookID, err := requireOwnedReadingBook(ctx, s.shelfDomain, s.logger, req.BookID, "note heading")
	if err != nil {
		return NoteHeadingDTO{}, err
	}
	folderID := strings.TrimSpace(req.FolderID)
	headingID := strings.TrimSpace(req.HeadingID)
	if !utils.IsStrictToken(folderID, maxNoteSyncIDLen) || !utils.IsStrictToken(headingID, maxNoteSyncIDLen) {
		return NoteHeadingDTO{}, apperr.Of(apperr.KindInvalidParams, nil)
	}

	updated, err := s.folderDomain.RenameHeading(ctx, userID, bookID, folderID, headingID, req.Title, s.now())
	if err != nil {
		return NoteHeadingDTO{}, s.mapFolderError(ctx, "rename note heading", userID, bookID, folderID, err)
	}
	return toNoteHeadingDTO(*updated), nil
}

// DeleteHeading 删除指定小节标题（H1 级联删子 H2 且笔记退回章顶；H2 笔记退回父 H1）。
func (s *noteFolderService) DeleteHeading(ctx context.Context, req DeleteNoteHeadingRequest) (DeleteNoteHeadingResponse, error) {
	userID, bookID, err := requireOwnedReadingBook(ctx, s.shelfDomain, s.logger, req.BookID, "note heading")
	if err != nil {
		return DeleteNoteHeadingResponse{}, err
	}
	folderID := strings.TrimSpace(req.FolderID)
	headingID := strings.TrimSpace(req.HeadingID)
	if !utils.IsStrictToken(folderID, maxNoteSyncIDLen) || !utils.IsStrictToken(headingID, maxNoteSyncIDLen) {
		return DeleteNoteHeadingResponse{}, apperr.Of(apperr.KindInvalidParams, nil)
	}

	if err := s.folderDomain.DeleteHeading(ctx, userID, bookID, folderID, headingID); err != nil {
		return DeleteNoteHeadingResponse{}, s.mapFolderError(ctx, "delete note heading", userID, bookID, folderID, err)
	}
	return DeleteNoteHeadingResponse{HeadingID: headingID}, nil
}

func requireOwnedReadingBook(
	ctx context.Context,
	shelfDomain domainbook.ShelfDomainService,
	logger *slog.Logger,
	rawBookID string,
	scene string,
) (string, string, error) {
	userID, err := requireSessionUserID(ctx)
	if err != nil {
		return "", "", err
	}
	bookID := strings.TrimSpace(rawBookID)
	if !utils.IsStrictToken(bookID, maxNoteSyncIDLen) {
		return "", "", apperr.Of(apperr.KindInvalidParams, nil)
	}
	if _, err := shelfDomain.GetBook(ctx, userID, bookID); err != nil {
		if errors.Is(err, domainbook.ErrBookNotFound) {
			return "", "", apperr.Of(apperr.KindReadingBookNotFound, err)
		}
		logger.ErrorContext(ctx, "failed to verify book ownership for "+scene,
			slog.String("user_id", userID),
			slog.String("book_id", bookID),
			slog.String("error", err.Error()),
		)
		return "", "", apperr.Of(apperr.KindReadingShelfServiceFailed, err)
	}
	return userID, bookID, nil
}

func (s *noteFolderService) mapFolderError(
	ctx context.Context,
	action string,
	userID string,
	bookID string,
	folderID string,
	err error,
) error {
	switch {
	case errors.Is(err, domainnote.ErrInvalidNoteFolder), errors.Is(err, domainnote.ErrInvalidNoteHeading):
		return apperr.Of(apperr.KindInvalidParams, err)
	case errors.Is(err, domainnote.ErrNoteFolderNotFound):
		return apperr.Of(apperr.KindReadingNoteFolderNotFound, err)
	case errors.Is(err, domainnote.ErrNoteFolderAlreadyExists):
		return apperr.Of(apperr.KindReadingNoteFolderAlreadyExists, err)
	case errors.Is(err, domainnote.ErrNoteFolderNotEmpty):
		return apperr.Of(apperr.KindReadingNoteFolderNotEmpty, err)
	case errors.Is(err, domainnote.ErrNoteHeadingNotFound):
		return apperr.Of(apperr.KindReadingNoteHeadingNotFound, err)
	default:
		s.logger.ErrorContext(ctx, "failed to "+action,
			slog.String("user_id", userID),
			slog.String("book_id", bookID),
			slog.String("folder_id", folderID),
			slog.String("error", err.Error()),
		)
		return apperr.Of(apperr.KindReadingShelfServiceFailed, err)
	}
}

func toNoteFolderDTO(f domainnote.NoteFolder) NoteFolderDTO {
	return NoteFolderDTO{
		FolderID:  f.FolderID,
		Name:      f.Name,
		SortOrder: f.SortOrder,
		NoteCount: f.NoteCount,
		CreatedAt: f.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt: f.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func toNoteHeadingDTO(h domainnote.NoteHeading) NoteHeadingDTO {
	return NoteHeadingDTO{
		HeadingID: h.HeadingID,
		Level:     h.Level,
		ParentID:  h.ParentID,
		Title:     h.Title,
		SortOrder: h.SortOrder,
	}
}

func toNoteItemDTO(n domainnote.Note) NoteItemDTO {
	nodeIDs := n.MindmapNodeIDs
	if nodeIDs == nil {
		nodeIDs = []string{}
	}
	return NoteItemDTO{
		NoteID:         n.NoteID,
		BookID:         n.BookID,
		FolderID:       n.FolderID,
		HeadingID:      n.HeadingID,
		ConceptID:      n.ConceptID,
		Type:           string(n.Type),
		Content:        n.Content,
		SourceQuote:    n.SourceQuote,
		Location:       n.Location,
		Source:         string(n.Source),
		SourceURL:      n.SourceURL,
		MindmapNodeIDs: nodeIDs,
		Starred:        n.Starred,
		Answer:         n.Answer,
		Resolved:       n.Resolved,
		Done:           n.Done,
		EmotionMood:    n.EmotionMood,
		SortOrder:      n.SortOrder,
		CreatedAt:      n.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:      n.UpdatedAt.UTC().Format(time.RFC3339),
	}
}
