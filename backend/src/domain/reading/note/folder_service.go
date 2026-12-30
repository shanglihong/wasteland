package note

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/shanglihong/wasteland/backend/src/utils"
)

type noteFolderDomainService struct {
	repo NoteFolderRepository
}

// NewNoteFolderDomainService 创建单书碎片目录领域服务实例。
func NewNoteFolderDomainService(repo NoteFolderRepository) NoteFolderDomainService {
	return &noteFolderDomainService{repo: repo}
}

// ListFolders 按排序值升序查询指定书籍的全部碎片目录及其可见笔记计数。
func (s *noteFolderDomainService) ListFolders(ctx context.Context, userID string, bookID string) ([]NoteFolder, error) {
	if s == nil || s.repo == nil {
		return nil, ErrInvalidNoteFolder
	}
	trimmedUserID := strings.TrimSpace(userID)
	trimmedBookID := strings.TrimSpace(bookID)
	if trimmedUserID == "" || trimmedBookID == "" {
		return nil, ErrInvalidNoteFolder
	}
	return s.repo.ListFoldersWithCount(ctx, trimmedUserID, trimmedBookID)
}

// GetFolderContent 查询指定碎片目录的主体内容（目录元信息、一二级小节标题与未软删碎片笔记）。
func (s *noteFolderDomainService) GetFolderContent(
	ctx context.Context,
	userID string,
	bookID string,
	folderID string,
) (*NoteFolderContent, error) {
	if s == nil || s.repo == nil {
		return nil, ErrInvalidNoteFolder
	}
	trimmedUserID := strings.TrimSpace(userID)
	trimmedBookID := strings.TrimSpace(bookID)
	trimmedFolderID := strings.TrimSpace(folderID)
	if trimmedUserID == "" || trimmedBookID == "" || trimmedFolderID == "" {
		return nil, ErrInvalidNoteFolder
	}
	return s.repo.GetFolderContent(ctx, trimmedUserID, trimmedBookID, trimmedFolderID)
}

// CreateFolder 创建手动碎片目录（source_chapter_ref 为空，sort_order 自动递增至末尾）。
func (s *noteFolderDomainService) CreateFolder(
	ctx context.Context,
	userID string,
	bookID string,
	rawName string,
	now time.Time,
) (*NoteFolder, error) {
	if s == nil || s.repo == nil {
		return nil, ErrInvalidNoteFolder
	}
	trimmedUserID := strings.TrimSpace(userID)
	trimmedBookID := strings.TrimSpace(bookID)
	if trimmedUserID == "" || trimmedBookID == "" {
		return nil, ErrInvalidNoteFolder
	}
	name, err := ValidateNoteFolderName(rawName)
	if err != nil {
		return nil, err
	}

	folderID, err := utils.GenerateSnowflakeID()
	if err != nil {
		return nil, fmt.Errorf("generate note folder id: %w", err)
	}
	utcNow := utils.NowUTCOr(now)
	folder := &NoteFolder{
		FolderID:  folderID,
		BookID:    trimmedBookID,
		UserID:    trimmedUserID,
		Name:      name,
		CreatedAt: utcNow,
		UpdatedAt: utcNow,
	}
	if err := s.repo.CreateFolder(ctx, folder); err != nil {
		return nil, err
	}
	return folder, nil
}

// RenameFolder 重命名碎片目录，保留 source_chapter_ref 不变以确保外部同步仍精准落位。
func (s *noteFolderDomainService) RenameFolder(
	ctx context.Context,
	userID string,
	bookID string,
	folderID string,
	rawName string,
	now time.Time,
) (*NoteFolder, error) {
	if s == nil || s.repo == nil {
		return nil, ErrInvalidNoteFolder
	}
	trimmedUserID := strings.TrimSpace(userID)
	trimmedBookID := strings.TrimSpace(bookID)
	trimmedFolderID := strings.TrimSpace(folderID)
	if trimmedUserID == "" || trimmedBookID == "" || trimmedFolderID == "" {
		return nil, ErrInvalidNoteFolder
	}
	name, err := ValidateNoteFolderName(rawName)
	if err != nil {
		return nil, err
	}
	return s.repo.RenameFolder(ctx, trimmedUserID, trimmedBookID, trimmedFolderID, name, utils.NowUTCOr(now))
}

// DeleteFolder 删除空碎片目录；若目录下仍存在未软删笔记则拒绝删除。
func (s *noteFolderDomainService) DeleteFolder(ctx context.Context, userID string, bookID string, folderID string) error {
	if s == nil || s.repo == nil {
		return ErrInvalidNoteFolder
	}
	trimmedUserID := strings.TrimSpace(userID)
	trimmedBookID := strings.TrimSpace(bookID)
	trimmedFolderID := strings.TrimSpace(folderID)
	if trimmedUserID == "" || trimmedBookID == "" || trimmedFolderID == "" {
		return ErrInvalidNoteFolder
	}
	return s.repo.DeleteEmptyFolder(ctx, trimmedUserID, trimmedBookID, trimmedFolderID)
}

// CreateHeading 在指定碎片目录下创建一级或二级小节标题。
func (s *noteFolderDomainService) CreateHeading(
	ctx context.Context,
	userID string,
	bookID string,
	folderID string,
	level uint8,
	parentID string,
	rawTitle string,
	now time.Time,
) (*NoteHeading, error) {
	if s == nil || s.repo == nil {
		return nil, ErrInvalidNoteHeading
	}
	trimmedUserID := strings.TrimSpace(userID)
	trimmedBookID := strings.TrimSpace(bookID)
	trimmedFolderID := strings.TrimSpace(folderID)
	trimmedParentID := strings.TrimSpace(parentID)
	if trimmedUserID == "" || trimmedBookID == "" || trimmedFolderID == "" {
		return nil, ErrInvalidNoteHeading
	}
	if level != 1 && level != 2 {
		return nil, ErrInvalidNoteHeading
	}
	if level == 1 && trimmedParentID != "" {
		return nil, ErrInvalidNoteHeading
	}
	if level == 2 && trimmedParentID == "" {
		return nil, ErrInvalidNoteHeading
	}
	title, err := ValidateNoteHeadingTitle(rawTitle)
	if err != nil {
		return nil, err
	}

	headingID, err := utils.GenerateSnowflakeID()
	if err != nil {
		return nil, fmt.Errorf("generate note heading id: %w", err)
	}
	utcNow := utils.NowUTCOr(now)
	heading := &NoteHeading{
		HeadingID: headingID,
		FolderID:  trimmedFolderID,
		BookID:    trimmedBookID,
		UserID:    trimmedUserID,
		Level:     level,
		ParentID:  trimmedParentID,
		Title:     title,
		CreatedAt: utcNow,
		UpdatedAt: utcNow,
	}
	if err := s.repo.CreateHeading(ctx, heading); err != nil {
		return nil, err
	}
	return heading, nil
}

// RenameHeading 重命名指定碎片目录内的小节标题。
func (s *noteFolderDomainService) RenameHeading(
	ctx context.Context,
	userID string,
	bookID string,
	folderID string,
	headingID string,
	rawTitle string,
	now time.Time,
) (*NoteHeading, error) {
	if s == nil || s.repo == nil {
		return nil, ErrInvalidNoteHeading
	}
	trimmedUserID := strings.TrimSpace(userID)
	trimmedBookID := strings.TrimSpace(bookID)
	trimmedFolderID := strings.TrimSpace(folderID)
	trimmedHeadingID := strings.TrimSpace(headingID)
	if trimmedUserID == "" || trimmedBookID == "" || trimmedFolderID == "" || trimmedHeadingID == "" {
		return nil, ErrInvalidNoteHeading
	}
	title, err := ValidateNoteHeadingTitle(rawTitle)
	if err != nil {
		return nil, err
	}
	return s.repo.RenameHeading(ctx, trimmedUserID, trimmedBookID, trimmedFolderID, trimmedHeadingID, title, utils.NowUTCOr(now))
}

// DeleteHeading 删除指定小节标题（H1 级联删子 H2 且笔记退回章顶；H2 笔记退回父 H1）。
func (s *noteFolderDomainService) DeleteHeading(
	ctx context.Context,
	userID string,
	bookID string,
	folderID string,
	headingID string,
) error {
	if s == nil || s.repo == nil {
		return ErrInvalidNoteHeading
	}
	trimmedUserID := strings.TrimSpace(userID)
	trimmedBookID := strings.TrimSpace(bookID)
	trimmedFolderID := strings.TrimSpace(folderID)
	trimmedHeadingID := strings.TrimSpace(headingID)
	if trimmedUserID == "" || trimmedBookID == "" || trimmedFolderID == "" || trimmedHeadingID == "" {
		return ErrInvalidNoteHeading
	}
	return s.repo.DeleteHeading(ctx, trimmedUserID, trimmedBookID, trimmedFolderID, trimmedHeadingID)
}
