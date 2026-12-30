package mysql

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	domainnote "github.com/shanglihong/wasteland/backend/src/domain/reading/note"
	"gorm.io/gorm"
)

var _ domainnote.MindmapRepository = (*ReadingMindmapRepository)(nil)

// ReadingMindmapRepository 基于 MySQL/GORM 实现书籍全局思维导图持久化仓储（无状态、并发安全）。
type ReadingMindmapRepository struct {
	db *gorm.DB
}

// NewReadingMindmapRepository 创建思维导图仓储适配器实例。
func NewReadingMindmapRepository(client *Client) (*ReadingMindmapRepository, error) {
	if client == nil || client.DB() == nil {
		return nil, errors.New("mysql client must not be nil")
	}
	return &ReadingMindmapRepository{db: client.DB()}, nil
}

func (r *ReadingMindmapRepository) ensureDB() error {
	if r == nil || r.db == nil {
		return errors.New("mysql reading mindmap repository is not initialized")
	}
	return nil
}

// GetMindmap 查询指定书籍的全局思维导图；尚未保存过时返回 (nil, nil)。
func (r *ReadingMindmapRepository) GetMindmap(ctx context.Context, userID string, bookID string) (*domainnote.BookMindmap, error) {
	if err := r.ensureDB(); err != nil {
		return nil, err
	}

	var row readingBookMindmapDO
	if err := r.db.WithContext(ctx).
		Where("user_id = ? AND book_id = ?", userID, bookID).
		First(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("query reading book mindmap: %w", err)
	}
	return toDomainBookMindmap(row)
}

// SaveMindmap 按乐观锁版本（或强制覆盖）保存单本书籍的全局思维导图，并返回落库后的最新实体。
func (r *ReadingMindmapRepository) SaveMindmap(
	ctx context.Context,
	userID string,
	bookID string,
	expectedVersion uint32,
	force bool,
	dataJSON json.RawMessage,
	nodeCount int,
	now time.Time,
) (*domainnote.BookMindmap, error) {
	if err := r.ensureDB(); err != nil {
		return nil, err
	}

	utcNow := now.UTC()
	newRow := func() readingBookMindmapDO {
		return readingBookMindmapDO{
			BookID:    bookID,
			UserID:    userID,
			Version:   1,
			NodeCount: uint32(nodeCount),
			DataJSON:  string(dataJSON),
			CreatedAt: utcNow,
			UpdatedAt: utcNow,
		}
	}

	if expectedVersion == 0 && !force {
		row := newRow()
		if err := r.db.WithContext(ctx).Create(&row).Error; err != nil {
			if isDuplicateKeyError(err) {
				return nil, domainnote.ErrMindmapVersionConflict
			}
			return nil, fmt.Errorf("insert reading book mindmap: %w", err)
		}
		return toDomainBookMindmap(row)
	}

	var savedRow readingBookMindmapDO
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		query := tx.Model(&readingBookMindmapDO{}).Where("user_id = ? AND book_id = ?", userID, bookID)
		if !force {
			query = query.Where("version = ?", expectedVersion)
		}

		res := query.Updates(map[string]any{
			"version":    gorm.Expr("version + 1"),
			"node_count": uint32(nodeCount),
			"data_json":  string(dataJSON),
			"updated_at": utcNow,
		})
		if res.Error != nil {
			return fmt.Errorf("update reading book mindmap: %w", res.Error)
		}

		if res.RowsAffected == 0 {
			if !force {
				return domainnote.ErrMindmapVersionConflict
			}
			row := newRow()
			if err := tx.Create(&row).Error; err != nil {
				if isDuplicateKeyError(err) {
					return domainnote.ErrMindmapVersionConflict
				}
				return fmt.Errorf("force insert reading book mindmap: %w", err)
			}
			savedRow = row
			return nil
		}

		if err := tx.Where("user_id = ? AND book_id = ?", userID, bookID).First(&savedRow).Error; err != nil {
			return fmt.Errorf("reload updated reading book mindmap: %w", err)
		}
		if validNodeIDs := domainnote.ExtractMindmapNodeIDs(dataJSON); len(validNodeIDs) > 0 {
			if err := tx.Where("book_id = ? AND node_id NOT IN ?", bookID, validNodeIDs).
				Delete(&readingNoteMindmapLinkDO{}).Error; err != nil {
				return fmt.Errorf("prune orphaned mindmap note links: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return toDomainBookMindmap(savedRow)
}
