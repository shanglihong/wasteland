package mysql

import (
	"context"
	"errors"
	"fmt"
	"time"

	domainnote "github.com/shanglihong/wasteland/backend/src/domain/reading/note"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var _ domainnote.NoteFolderRepository = (*ReadingNoteFolderRepository)(nil)

// ReadingNoteFolderRepository 基于 MySQL/GORM 实现单书碎片目录持久化仓储（无状态、并发安全）。
type ReadingNoteFolderRepository struct {
	db *gorm.DB
}

// NewReadingNoteFolderRepository 创建碎片目录仓储适配器实例。
func NewReadingNoteFolderRepository(client *Client) (*ReadingNoteFolderRepository, error) {
	if client == nil || client.DB() == nil {
		return nil, errors.New("mysql client must not be nil")
	}
	return &ReadingNoteFolderRepository{db: client.DB()}, nil
}

func (r *ReadingNoteFolderRepository) ensureDB() error {
	if r == nil || r.db == nil {
		return errors.New("mysql reading note folder repository is not initialized")
	}
	return nil
}

// ListFoldersWithCount 按排序值升序查询指定书籍的全部碎片目录，并聚合未软删笔记数量。
func (r *ReadingNoteFolderRepository) ListFoldersWithCount(
	ctx context.Context,
	userID string,
	bookID string,
) ([]domainnote.NoteFolder, error) {
	if err := r.ensureDB(); err != nil {
		return nil, err
	}

	var rows []readingNoteFolderDO
	if err := r.db.WithContext(ctx).
		Where("user_id = ? AND book_id = ?", userID, bookID).
		Order("sort_order ASC, id ASC").
		Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("list reading note folders: %w", err)
	}
	if len(rows) == 0 {
		return nil, nil
	}

	type countRow struct {
		FolderID string `gorm:"column:folder_id"`
		Cnt      int    `gorm:"column:cnt"`
	}
	var countRows []countRow
	if err := r.db.WithContext(ctx).
		Model(&readingNoteDO{}).
		Select("folder_id, COUNT(*) AS cnt").
		Where("user_id = ? AND book_id = ? AND deleted_at IS NULL", userID, bookID).
		Group("folder_id").
		Find(&countRows).Error; err != nil {
		return nil, fmt.Errorf("count reading notes by folder: %w", err)
	}

	counts := make(map[string]int, len(countRows))
	for _, c := range countRows {
		counts[c.FolderID] = c.Cnt
	}

	out := make([]domainnote.NoteFolder, 0, len(rows))
	for _, row := range rows {
		folder := toDomainNoteFolder(row)
		folder.NoteCount = counts[folder.FolderID]
		out = append(out, folder)
	}
	return out, nil
}

// GetFolderContent 查询单个碎片目录的主体内容：目录信息、一二级标题、未软删碎片笔记及其关联的导图节点 ID。
func (r *ReadingNoteFolderRepository) GetFolderContent(
	ctx context.Context,
	userID string,
	bookID string,
	folderID string,
) (*domainnote.NoteFolderContent, error) {
	if err := r.ensureDB(); err != nil {
		return nil, err
	}

	var folderRow readingNoteFolderDO
	if err := r.db.WithContext(ctx).
		Where("user_id = ? AND book_id = ? AND folder_id = ?", userID, bookID, folderID).
		First(&folderRow).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domainnote.ErrNoteFolderNotFound
		}
		return nil, fmt.Errorf("query reading note folder: %w", err)
	}

	var headingRows []readingNoteHeadingDO
	if err := r.db.WithContext(ctx).
		Where("user_id = ? AND book_id = ? AND folder_id = ?", userID, bookID, folderID).
		Order("level ASC, sort_order ASC, id ASC").
		Find(&headingRows).Error; err != nil {
		return nil, fmt.Errorf("list reading note headings in folder: %w", err)
	}

	var noteRows []readingNoteDO
	if err := r.db.WithContext(ctx).
		Where("user_id = ? AND book_id = ? AND folder_id = ? AND deleted_at IS NULL", userID, bookID, folderID).
		Order("sort_order ASC, id ASC").
		Find(&noteRows).Error; err != nil {
		return nil, fmt.Errorf("list reading notes in folder: %w", err)
	}

	var linksByNote map[string][]string
	if len(noteRows) > 0 {
		linksByNote = make(map[string][]string, len(noteRows))
		noteIDs := make([]string, 0, len(noteRows))
		for _, row := range noteRows {
			noteIDs = append(noteIDs, row.NoteID)
		}
		var linkRows []readingNoteMindmapLinkDO
		if err := r.db.WithContext(ctx).
			Where("book_id = ? AND note_id IN ?", bookID, noteIDs).
			Order("id ASC").
			Find(&linkRows).Error; err != nil {
			return nil, fmt.Errorf("list reading note mindmap links: %w", err)
		}
		for _, link := range linkRows {
			linksByNote[link.NoteID] = append(linksByNote[link.NoteID], link.NodeID)
		}
	}

	headings := make([]domainnote.NoteHeading, 0, len(headingRows))
	for _, row := range headingRows {
		headings = append(headings, toDomainNoteHeading(row))
	}

	notes := make([]domainnote.Note, 0, len(noteRows))
	for _, row := range noteRows {
		notes = append(notes, toDomainNote(row, linksByNote[row.NoteID]))
	}

	folder := toDomainNoteFolder(folderRow)
	folder.NoteCount = len(notes)

	return &domainnote.NoteFolderContent{
		Folder:   folder,
		Headings: headings,
		Notes:    notes,
	}, nil
}

// CreateFolder 在事务内按当前最大 sort_order + 1 插入新目录，同名冲突映射为 ErrNoteFolderAlreadyExists。
func (r *ReadingNoteFolderRepository) CreateFolder(ctx context.Context, folder *domainnote.NoteFolder) error {
	if err := r.ensureDB(); err != nil {
		return err
	}
	if folder == nil {
		return domainnote.ErrInvalidNoteFolder
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var maxOrder uint32
		if err := tx.Model(&readingNoteFolderDO{}).
			Select("COALESCE(MAX(sort_order), 0)").
			Where("user_id = ? AND book_id = ?", folder.UserID, folder.BookID).
			Scan(&maxOrder).Error; err != nil {
			return fmt.Errorf("query max note folder sort_order: %w", err)
		}

		folder.SortOrder = maxOrder + 1
		row := toReadingNoteFolderDO(*folder)
		if err := tx.Create(&row).Error; err != nil {
			if isDuplicateKeyError(err) {
				return domainnote.ErrNoteFolderAlreadyExists
			}
			return fmt.Errorf("insert reading note folder: %w", err)
		}
		folder.ID = row.ID
		return nil
	})
}

// RenameFolder 仅更新目录名称与 updated_at（保留 source_chapter_ref 不变），并返回更新后的目录及可见笔记数。
func (r *ReadingNoteFolderRepository) RenameFolder(
	ctx context.Context,
	userID string,
	bookID string,
	folderID string,
	name string,
	updatedAt time.Time,
) (*domainnote.NoteFolder, error) {
	if err := r.ensureDB(); err != nil {
		return nil, err
	}

	utcNow := updatedAt.UTC()
	var updated domainnote.NoteFolder
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var row readingNoteFolderDO
		if err := tx.Where("user_id = ? AND book_id = ? AND folder_id = ?", userID, bookID, folderID).
			First(&row).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domainnote.ErrNoteFolderNotFound
			}
			return fmt.Errorf("query reading note folder before rename: %w", err)
		}

		if err := tx.Model(&readingNoteFolderDO{}).
			Where("id = ?", row.ID).
			Updates(map[string]any{
				"name":       name,
				"updated_at": utcNow,
			}).Error; err != nil {
			if isDuplicateKeyError(err) {
				return domainnote.ErrNoteFolderAlreadyExists
			}
			return fmt.Errorf("rename reading note folder: %w", err)
		}

		var visibleCount int64
		if err := tx.Model(&readingNoteDO{}).
			Where("user_id = ? AND book_id = ? AND folder_id = ? AND deleted_at IS NULL", userID, bookID, folderID).
			Count(&visibleCount).Error; err != nil {
			return fmt.Errorf("count visible notes in folder: %w", err)
		}

		row.Name = name
		row.UpdatedAt = utcNow
		updated = toDomainNoteFolder(row)
		updated.NoteCount = int(visibleCount)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

// DeleteEmptyFolder 事务内校验目录下无可见笔记（deleted_at IS NULL）后硬删目录及其下小节标题，保留软删墓碑笔记不动。
func (r *ReadingNoteFolderRepository) DeleteEmptyFolder(
	ctx context.Context,
	userID string,
	bookID string,
	folderID string,
) error {
	if err := r.ensureDB(); err != nil {
		return err
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var folderRow readingNoteFolderDO
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("user_id = ? AND book_id = ? AND folder_id = ?", userID, bookID, folderID).
			First(&folderRow).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domainnote.ErrNoteFolderNotFound
			}
			return fmt.Errorf("lock reading note folder before delete: %w", err)
		}

		var visibleNotes int64
		if err := tx.Model(&readingNoteDO{}).
			Where("user_id = ? AND book_id = ? AND folder_id = ? AND deleted_at IS NULL", userID, bookID, folderID).
			Count(&visibleNotes).Error; err != nil {
			return fmt.Errorf("count visible notes before deleting folder: %w", err)
		}
		if visibleNotes > 0 {
			return domainnote.ErrNoteFolderNotEmpty
		}

		if err := tx.Where("user_id = ? AND book_id = ? AND folder_id = ?", userID, bookID, folderID).
			Delete(&readingNoteHeadingDO{}).Error; err != nil {
			return fmt.Errorf("delete reading note headings in folder: %w", err)
		}
		if err := tx.Where("user_id = ? AND book_id = ? AND folder_id = ?", userID, bookID, folderID).
			Delete(&readingNoteFolderDO{}).Error; err != nil {
			return fmt.Errorf("delete reading note folder: %w", err)
		}
		return nil
	})
}

// CreateHeading 在事务内校验目录与父级一级标题归属后，按同级 MAX(sort_order)+1 插入小节标题。
func (r *ReadingNoteFolderRepository) CreateHeading(ctx context.Context, heading *domainnote.NoteHeading) error {
	if err := r.ensureDB(); err != nil {
		return err
	}
	if heading == nil {
		return domainnote.ErrInvalidNoteHeading
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var folderExists int64
		if err := tx.Model(&readingNoteFolderDO{}).
			Where("user_id = ? AND book_id = ? AND folder_id = ?", heading.UserID, heading.BookID, heading.FolderID).
			Count(&folderExists).Error; err != nil {
			return fmt.Errorf("check note folder existence before creating heading: %w", err)
		}
		if folderExists == 0 {
			return domainnote.ErrNoteFolderNotFound
		}

		if heading.Level == 2 {
			var parentExists int64
			if err := tx.Model(&readingNoteHeadingDO{}).
				Where("user_id = ? AND book_id = ? AND folder_id = ? AND heading_id = ? AND level = 1",
					heading.UserID, heading.BookID, heading.FolderID, heading.ParentID).
				Count(&parentExists).Error; err != nil {
				return fmt.Errorf("check parent heading existence: %w", err)
			}
			if parentExists == 0 {
				return domainnote.ErrNoteHeadingNotFound
			}
		}

		var maxOrder uint32
		if err := tx.Model(&readingNoteHeadingDO{}).
			Select("COALESCE(MAX(sort_order), 0)").
			Where("user_id = ? AND book_id = ? AND folder_id = ? AND level = ? AND parent_id = ?",
				heading.UserID, heading.BookID, heading.FolderID, heading.Level, heading.ParentID).
			Scan(&maxOrder).Error; err != nil {
			return fmt.Errorf("query max note heading sort_order: %w", err)
		}

		heading.SortOrder = maxOrder + 1
		row := toReadingNoteHeadingDO(*heading)
		if err := tx.Create(&row).Error; err != nil {
			return fmt.Errorf("insert reading note heading: %w", err)
		}
		heading.ID = row.ID
		return nil
	})
}

// RenameHeading 仅更新小节标题名称与 updated_at。
func (r *ReadingNoteFolderRepository) RenameHeading(
	ctx context.Context,
	userID string,
	bookID string,
	folderID string,
	headingID string,
	title string,
	updatedAt time.Time,
) (*domainnote.NoteHeading, error) {
	if err := r.ensureDB(); err != nil {
		return nil, err
	}

	utcNow := updatedAt.UTC()
	var updated domainnote.NoteHeading
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var row readingNoteHeadingDO
		if err := tx.Where("user_id = ? AND book_id = ? AND folder_id = ? AND heading_id = ?",
			userID, bookID, folderID, headingID).
			First(&row).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domainnote.ErrNoteHeadingNotFound
			}
			return fmt.Errorf("query reading note heading before rename: %w", err)
		}

		if err := tx.Model(&readingNoteHeadingDO{}).
			Where("id = ?", row.ID).
			Updates(map[string]any{
				"title":      title,
				"updated_at": utcNow,
			}).Error; err != nil {
			return fmt.Errorf("rename reading note heading: %w", err)
		}

		row.Title = title
		row.UpdatedAt = utcNow
		updated = toDomainNoteHeading(row)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

// DeleteHeading 事务内删除小节标题并将受影响笔记退回上级（H1 -> 章顶 ""，H2 -> 父 H1），绝不删除笔记。
func (r *ReadingNoteFolderRepository) DeleteHeading(
	ctx context.Context,
	userID string,
	bookID string,
	folderID string,
	headingID string,
) error {
	if err := r.ensureDB(); err != nil {
		return err
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var target readingNoteHeadingDO
		if err := tx.Where("user_id = ? AND book_id = ? AND folder_id = ? AND heading_id = ?",
			userID, bookID, folderID, headingID).
			First(&target).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domainnote.ErrNoteHeadingNotFound
			}
			return fmt.Errorf("query reading note heading before delete: %w", err)
		}

		removeIDs := []string{target.HeadingID}
		fallbackHeadingID := ""
		if target.Level == 1 {
			var childIDs []string
			if err := tx.Model(&readingNoteHeadingDO{}).
				Where("user_id = ? AND book_id = ? AND folder_id = ? AND parent_id = ?",
					userID, bookID, folderID, target.HeadingID).
				Pluck("heading_id", &childIDs).Error; err != nil {
				return fmt.Errorf("list child note headings before delete: %w", err)
			}
			removeIDs = append(removeIDs, childIDs...)
		} else {
			fallbackHeadingID = target.ParentID
		}

		if err := tx.Model(&readingNoteDO{}).
			Where("user_id = ? AND book_id = ? AND folder_id = ? AND deleted_at IS NULL AND heading_id IN ?",
				userID, bookID, folderID, removeIDs).
			Update("heading_id", fallbackHeadingID).Error; err != nil {
			return fmt.Errorf("fallback notes heading_id on heading delete: %w", err)
		}

		if err := tx.Where("user_id = ? AND book_id = ? AND folder_id = ? AND heading_id IN ?",
			userID, bookID, folderID, removeIDs).
			Delete(&readingNoteHeadingDO{}).Error; err != nil {
			return fmt.Errorf("delete reading note headings: %w", err)
		}
		return nil
	})
}
