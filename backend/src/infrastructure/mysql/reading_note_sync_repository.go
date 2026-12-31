package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	domainnote "github.com/shanglihong/wasteland/backend/src/domain/reading/note"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var _ domainnote.NoteSyncRepository = (*ReadingNoteSyncRepository)(nil)

// ReadingNoteSyncRepository 基于 MySQL/GORM 实现单书笔记增量同步持久化仓储（无状态、并发安全）。
type ReadingNoteSyncRepository struct {
	db *gorm.DB
}

// NewReadingNoteSyncRepository 创建笔记同步仓储适配器实例。
func NewReadingNoteSyncRepository(client *Client) (*ReadingNoteSyncRepository, error) {
	if client == nil || client.DB() == nil {
		return nil, errors.New("mysql client must not be nil")
	}
	return &ReadingNoteSyncRepository{db: client.DB()}, nil
}

func (r *ReadingNoteSyncRepository) ensureDB() error {
	if r == nil || r.db == nil {
		return errors.New("mysql reading note sync repository is not initialized")
	}
	return nil
}

// ListFoldersByBook 按排序值升序查询指定书籍的全部碎片目录。
func (r *ReadingNoteSyncRepository) ListFoldersByBook(ctx context.Context, userID string, bookID string) ([]domainnote.NoteFolder, error) {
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

	out := make([]domainnote.NoteFolder, 0, len(rows))
	for _, row := range rows {
		out = append(out, toDomainNoteFolder(row))
	}
	return out, nil
}

// ListHeadingsByBook 按排序值升序查询指定书籍的全部小节标题（层级过滤由领域层统一执行）。
func (r *ReadingNoteSyncRepository) ListHeadingsByBook(ctx context.Context, userID string, bookID string) ([]domainnote.NoteHeading, error) {
	if err := r.ensureDB(); err != nil {
		return nil, err
	}

	var rows []readingNoteHeadingDO
	if err := r.db.WithContext(ctx).
		Where("user_id = ? AND book_id = ?", userID, bookID).
		Order("folder_id ASC, level ASC, sort_order ASC, id ASC").
		Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("list reading note headings: %w", err)
	}

	out := make([]domainnote.NoteHeading, 0, len(rows))
	for _, row := range rows {
		out = append(out, toDomainNoteHeading(row))
	}
	return out, nil
}

// ListSourceRefIDsByBook 查询指定书籍与外部来源下全部已存在的 source_ref_id（含已软删墓碑），用于防重与防复活。
func (r *ReadingNoteSyncRepository) ListSourceRefIDsByBook(
	ctx context.Context,
	userID string,
	bookID string,
	source domainnote.NoteSource,
) (map[string]struct{}, error) {
	if err := r.ensureDB(); err != nil {
		return nil, err
	}

	var refIDs []string
	if err := r.db.WithContext(ctx).
		Model(&readingNoteDO{}).
		Where("user_id = ? AND book_id = ? AND source = ? AND source_ref_id IS NOT NULL", userID, bookID, string(source)).
		Pluck("source_ref_id", &refIDs).Error; err != nil {
		return nil, fmt.Errorf("list reading note source_ref_ids: %w", err)
	}

	out := make(map[string]struct{}, len(refIDs))
	for _, ref := range refIDs {
		if ref != "" {
			out[ref] = struct{}{}
		}
	}
	return out, nil
}

// MaxNoteSortOrderByGroup 按 (folder_id, heading_id) 查询指定书籍各未软删分组当前最大的 sort_order，
// 确保增量同步入库的新笔记稳定追加到对应章顶或小节末尾，不破坏已有排序。
func (r *ReadingNoteSyncRepository) MaxNoteSortOrderByGroup(
	ctx context.Context,
	userID string,
	bookID string,
) (map[domainnote.NoteGroupKey]uint32, error) {
	if err := r.ensureDB(); err != nil {
		return nil, err
	}

	type maxOrderRow struct {
		FolderID  string `gorm:"column:folder_id"`
		HeadingID string `gorm:"column:heading_id"`
		MaxOrder  uint32 `gorm:"column:max_order"`
	}
	var rows []maxOrderRow
	if err := r.db.WithContext(ctx).
		Model(&readingNoteDO{}).
		Select("folder_id, heading_id, COALESCE(MAX(sort_order), 0) AS max_order").
		Where("user_id = ? AND book_id = ? AND deleted_at IS NULL", userID, bookID).
		Group("folder_id, heading_id").
		Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("query max note sort_order by group: %w", err)
	}

	out := make(map[domainnote.NoteGroupKey]uint32, len(rows))
	for _, row := range rows {
		if row.FolderID != "" {
			out[domainnote.NoteGroupKey{FolderID: row.FolderID, HeadingID: row.HeadingID}] = row.MaxOrder
		}
	}
	return out, nil
}

// LatestSyncedNoteTime 查询指定书籍与外部来源下已同步笔记（含软删墓碑）的最新 created_at，
// 供定时任务与外部最近笔记时间比对，跳过无变化的书籍。
func (r *ReadingNoteSyncRepository) LatestSyncedNoteTime(
	ctx context.Context,
	userID string,
	bookID string,
	source domainnote.NoteSource,
) (time.Time, error) {
	if err := r.ensureDB(); err != nil {
		return time.Time{}, err
	}

	var latest sql.NullTime
	if err := r.db.WithContext(ctx).
		Model(&readingNoteDO{}).
		Select("MAX(created_at)").
		Where("user_id = ? AND book_id = ? AND source = ?", userID, bookID, string(source)).
		Row().
		Scan(&latest); err != nil {
		return time.Time{}, fmt.Errorf("query latest synced note time: %w", err)
	}
	if !latest.Valid || latest.Time.IsZero() {
		return time.Time{}, nil
	}
	return latest.Time.UTC(), nil
}

// BatchCreateSyncData 在单事务内增量写入新目录、新小节与新笔记，对笔记唯一键冲突按幂等忽略兜底，返回实际新建数量。
func (r *ReadingNoteSyncRepository) BatchCreateSyncData(
	ctx context.Context,
	folders []domainnote.NoteFolder,
	headings []domainnote.NoteHeading,
	notes []domainnote.Note,
) (int, int, error) {
	if err := r.ensureDB(); err != nil {
		return 0, 0, err
	}
	if len(folders) == 0 && len(headings) == 0 && len(notes) == 0 {
		return 0, 0, nil
	}

	var (
		createdFolders int
		createdNotes   int
	)
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if len(folders) > 0 {
			folderRows := make([]readingNoteFolderDO, 0, len(folders))
			for _, f := range folders {
				folderRows = append(folderRows, toReadingNoteFolderDO(f))
			}
			// 目录插入严禁静默忽略：若并发导致目录唯一键冲突，必须回滚整事务，防止后续小节与笔记落库为孤儿记录。
			res := tx.Create(&folderRows)
			if res.Error != nil {
				return fmt.Errorf("batch insert reading note folders: %w", res.Error)
			}
			createdFolders = int(res.RowsAffected)
		}

		if len(headings) > 0 {
			headingRows := make([]readingNoteHeadingDO, 0, len(headings))
			for _, h := range headings {
				headingRows = append(headingRows, toReadingNoteHeadingDO(h))
			}
			// 小节插入同样严禁静默忽略：防止并发冲突导致笔记引用不存在的 heading_id。
			if res := tx.Create(&headingRows); res.Error != nil {
				return fmt.Errorf("batch insert reading note headings: %w", res.Error)
			}
		}

		if len(notes) > 0 {
			noteRows := make([]readingNoteDO, 0, len(notes))
			for _, n := range notes {
				noteRows = append(noteRows, toReadingNoteDO(n))
			}
			res := tx.Clauses(clause.OnConflict{DoNothing: true}).CreateInBatches(&noteRows, 100)
			if res.Error != nil {
				return fmt.Errorf("batch insert reading notes: %w", res.Error)
			}
			createdNotes = int(res.RowsAffected)
		}
		return nil
	})
	if err != nil {
		return 0, 0, err
	}
	return createdFolders, createdNotes, nil
}
