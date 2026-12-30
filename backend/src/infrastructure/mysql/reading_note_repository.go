package mysql

import (
	"context"
	"errors"
	"fmt"
	"time"

	domainnote "github.com/shanglihong/wasteland/backend/src/domain/reading/note"
	"gorm.io/gorm"
)

var _ domainnote.NoteRepository = (*ReadingNoteRepository)(nil)

// ReadingNoteRepository 基于 MySQL/GORM 实现单书碎片笔记持久化仓储（无状态、并发安全）。
type ReadingNoteRepository struct {
	db *gorm.DB
}

// NewReadingNoteRepository 创建碎片笔记仓储适配器实例。
func NewReadingNoteRepository(client *Client) (*ReadingNoteRepository, error) {
	if client == nil || client.DB() == nil {
		return nil, errors.New("mysql client must not be nil")
	}
	return &ReadingNoteRepository{db: client.DB()}, nil
}

func (r *ReadingNoteRepository) ensureDB() error {
	if r == nil || r.db == nil {
		return errors.New("mysql reading note repository is not initialized")
	}
	return nil
}

// CreateNote 在事务内校验目录与小节归属后，按目标分组 MAX(sort_order)+1 插入手工碎片笔记。
func (r *ReadingNoteRepository) CreateNote(ctx context.Context, note *domainnote.Note) error {
	if err := r.ensureDB(); err != nil {
		return err
	}
	if note == nil {
		return domainnote.ErrInvalidNote
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := verifyFolderAndHeading(tx, note.UserID, note.BookID, note.FolderID, note.HeadingID); err != nil {
			return err
		}

		var maxOrder uint32
		if err := tx.Model(&readingNoteDO{}).
			Select("COALESCE(MAX(sort_order), 0)").
			Where("user_id = ? AND book_id = ? AND folder_id = ? AND heading_id = ? AND deleted_at IS NULL",
				note.UserID, note.BookID, note.FolderID, note.HeadingID).
			Scan(&maxOrder).Error; err != nil {
			return fmt.Errorf("query max note sort_order: %w", err)
		}

		note.SortOrder = maxOrder + 1
		row := toReadingNoteDO(*note)
		if err := tx.Create(&row).Error; err != nil {
			return fmt.Errorf("insert reading note: %w", err)
		}
		note.ID = row.ID
		return nil
	})
}

// UpdateNote 在事务内读取目标笔记、交由领域层回调完成字段变更并校验新归属，最后持久化回写。
func (r *ReadingNoteRepository) UpdateNote(
	ctx context.Context,
	userID string,
	bookID string,
	noteID string,
	mutate func(*domainnote.Note) error,
) (*domainnote.Note, error) {
	if err := r.ensureDB(); err != nil {
		return nil, err
	}
	if mutate == nil {
		return nil, domainnote.ErrInvalidNote
	}

	var updated domainnote.Note
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var row readingNoteDO
		if err := tx.Where("user_id = ? AND book_id = ? AND note_id = ? AND deleted_at IS NULL",
			userID, bookID, noteID).
			First(&row).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domainnote.ErrNoteNotFound
			}
			return fmt.Errorf("query reading note before update: %w", err)
		}

		links, err := loadNoteMindmapLinks(tx, bookID, noteID)
		if err != nil {
			return err
		}

		prevFolderID := row.FolderID
		prevHeadingID := row.HeadingID
		entity := toDomainNote(row, links)
		if err := mutate(&entity); err != nil {
			return err
		}

		if err := verifyFolderAndHeading(tx, userID, bookID, entity.FolderID, entity.HeadingID); err != nil {
			return err
		}

		// 若归属分组发生变化，将排序值顺延至新分组末尾。
		if entity.FolderID != prevFolderID || entity.HeadingID != prevHeadingID {
			var maxOrder uint32
			if err := tx.Model(&readingNoteDO{}).
				Select("COALESCE(MAX(sort_order), 0)").
				Where("user_id = ? AND book_id = ? AND folder_id = ? AND heading_id = ? AND deleted_at IS NULL AND note_id <> ?",
					userID, bookID, entity.FolderID, entity.HeadingID, noteID).
				Scan(&maxOrder).Error; err != nil {
				return fmt.Errorf("query max note sort_order on update: %w", err)
			}
			entity.SortOrder = maxOrder + 1
		}

		if err := tx.Model(&readingNoteDO{}).
			Where("id = ?", row.ID).
			Updates(map[string]any{
				"folder_id":    entity.FolderID,
				"heading_id":   entity.HeadingID,
				"concept_id":   entity.ConceptID,
				"type":         string(entity.Type),
				"content":      entity.Content,
				"source_quote": optionalStringPtr(entity.SourceQuote),
				"location":     entity.Location,
				"starred":      entity.Starred,
				"answer":       optionalStringPtr(entity.Answer),
				"resolved":     entity.Resolved,
				"done":         entity.Done,
				"emotion_mood": entity.EmotionMood,
				"sort_order":   entity.SortOrder,
				"updated_at":   entity.UpdatedAt.UTC(),
			}).Error; err != nil {
			return fmt.Errorf("update reading note: %w", err)
		}

		updated = entity
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

// SoftDeleteNote 事务内软删除碎片笔记（保留墓碑防止外部同步复活）并清理其导图节点关联。
func (r *ReadingNoteRepository) SoftDeleteNote(
	ctx context.Context,
	userID string,
	bookID string,
	noteID string,
	deletedAt time.Time,
) error {
	if err := r.ensureDB(); err != nil {
		return err
	}

	utcNow := deletedAt.UTC()
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&readingNoteDO{}).
			Where("user_id = ? AND book_id = ? AND note_id = ? AND deleted_at IS NULL",
				userID, bookID, noteID).
			Updates(map[string]any{
				"deleted_at": utcNow,
				"updated_at": utcNow,
			})
		if res.Error != nil {
			return fmt.Errorf("soft delete reading note: %w", res.Error)
		}
		if res.RowsAffected == 0 {
			return domainnote.ErrNoteNotFound
		}

		if err := tx.Where("book_id = ? AND note_id = ?", bookID, noteID).
			Delete(&readingNoteMindmapLinkDO{}).Error; err != nil {
			return fmt.Errorf("delete mindmap links on note delete: %w", err)
		}
		return nil
	})
}

// MoveNote 事务内将笔记挪动到目标目录/小节并按目标锚点精确重排分组内全部可见笔记的 sort_order（1..N）。
func (r *ReadingNoteRepository) MoveNote(
	ctx context.Context,
	userID string,
	bookID string,
	noteID string,
	targetFolderID string,
	targetHeadingID string,
	targetNoteID string,
	position string,
	updatedAt time.Time,
) (*domainnote.Note, error) {
	if err := r.ensureDB(); err != nil {
		return nil, err
	}

	utcNow := updatedAt.UTC()
	var moved domainnote.Note
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var row readingNoteDO
		if err := tx.Where("user_id = ? AND book_id = ? AND note_id = ? AND deleted_at IS NULL",
			userID, bookID, noteID).
			First(&row).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domainnote.ErrNoteNotFound
			}
			return fmt.Errorf("query reading note before move: %w", err)
		}

		destFolderID := targetFolderID
		if destFolderID == "" {
			destFolderID = row.FolderID
		}
		if err := verifyFolderAndHeading(tx, userID, bookID, destFolderID, targetHeadingID); err != nil {
			return err
		}

		var siblings []readingNoteDO
		if err := tx.Where("user_id = ? AND book_id = ? AND folder_id = ? AND heading_id = ? AND deleted_at IS NULL",
			userID, bookID, destFolderID, targetHeadingID).
			Order("sort_order ASC, id ASC").
			Find(&siblings).Error; err != nil {
			return fmt.Errorf("list sibling notes before move: %w", err)
		}

		remaining := make([]readingNoteDO, 0, len(siblings))
		for _, item := range siblings {
			if item.NoteID != noteID {
				remaining = append(remaining, item)
			}
		}

		insertIdx := len(remaining)
		if targetNoteID != "" {
			found := false
			for idx, item := range remaining {
				if item.NoteID == targetNoteID {
					found = true
					if position == "before" {
						insertIdx = idx
					} else {
						insertIdx = idx + 1
					}
					break
				}
			}
			if !found {
				return domainnote.ErrNoteNotFound
			}
		}

		ordered := make([]readingNoteDO, 0, len(remaining)+1)
		ordered = append(ordered, remaining[:insertIdx]...)
		ordered = append(ordered, row)
		ordered = append(ordered, remaining[insertIdx:]...)

		var movedSortOrder uint32
		for idx, item := range ordered {
			nextOrder := uint32(idx + 1)
			if item.NoteID == noteID {
				movedSortOrder = nextOrder
				if err := tx.Model(&readingNoteDO{}).
					Where("id = ?", item.ID).
					Updates(map[string]any{
						"folder_id":  destFolderID,
						"heading_id": targetHeadingID,
						"sort_order": nextOrder,
						"updated_at": utcNow,
					}).Error; err != nil {
					return fmt.Errorf("update moved reading note: %w", err)
				}
			} else if item.SortOrder != nextOrder {
				if err := tx.Model(&readingNoteDO{}).
					Where("id = ?", item.ID).
					Update("sort_order", nextOrder).Error; err != nil {
					return fmt.Errorf("reorder sibling reading note: %w", err)
				}
			}
		}

		links, err := loadNoteMindmapLinks(tx, bookID, noteID)
		if err != nil {
			return err
		}

		row.FolderID = destFolderID
		row.HeadingID = targetHeadingID
		row.SortOrder = movedSortOrder
		row.UpdatedAt = utcNow
		moved = toDomainNote(row, links)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &moved, nil
}

func verifyFolderAndHeading(tx *gorm.DB, userID string, bookID string, folderID string, headingID string) error {
	var folderExists int64
	if err := tx.Model(&readingNoteFolderDO{}).
		Where("user_id = ? AND book_id = ? AND folder_id = ?", userID, bookID, folderID).
		Count(&folderExists).Error; err != nil {
		return fmt.Errorf("check note folder existence: %w", err)
	}
	if folderExists == 0 {
		return domainnote.ErrNoteFolderNotFound
	}
	if headingID == "" {
		return nil
	}
	var headingExists int64
	if err := tx.Model(&readingNoteHeadingDO{}).
		Where("user_id = ? AND book_id = ? AND folder_id = ? AND heading_id = ?",
			userID, bookID, folderID, headingID).
		Count(&headingExists).Error; err != nil {
		return fmt.Errorf("check note heading existence: %w", err)
	}
	if headingExists == 0 {
		return domainnote.ErrNoteHeadingNotFound
	}
	return nil
}

func loadNoteMindmapLinks(tx *gorm.DB, bookID string, noteID string) ([]string, error) {
	var linkRows []readingNoteMindmapLinkDO
	if err := tx.Where("book_id = ? AND note_id = ?", bookID, noteID).
		Order("id ASC").
		Find(&linkRows).Error; err != nil {
		return nil, fmt.Errorf("load reading note mindmap links: %w", err)
	}
	if len(linkRows) == 0 {
		return nil, nil
	}
	nodeIDs := make([]string, 0, len(linkRows))
	for _, link := range linkRows {
		nodeIDs = append(nodeIDs, link.NodeID)
	}
	return nodeIDs, nil
}
