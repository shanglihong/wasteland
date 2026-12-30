package mysql

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	domainbook "github.com/shanglihong/wasteland/backend/src/domain/reading/book"
	"gorm.io/gorm"
)

var _ domainbook.ShelfRepository = (*ReadingShelfRepository)(nil)

// ReadingShelfRepository 基于 MySQL/GORM 实现个人书架书籍、标签与多对多关联仓储（无状态、并发安全）。
type ReadingShelfRepository struct {
	db *gorm.DB
}

// NewReadingShelfRepository 创建书架仓储适配器实例。
func NewReadingShelfRepository(client *Client) (*ReadingShelfRepository, error) {
	if client == nil || client.DB() == nil {
		return nil, errors.New("mysql client must not be nil")
	}
	return &ReadingShelfRepository{db: client.DB()}, nil
}

func (r *ReadingShelfRepository) ensureDB() error {
	if r == nil || r.db == nil {
		return errors.New("mysql reading shelf repository is not initialized")
	}
	return nil
}

// ListBooks 按状态、多选标签交集与书名/作者关键词查询用户书架书籍列表，并一次性回填关联标签。
func (r *ReadingShelfRepository) ListBooks(ctx context.Context, filter domainbook.ShelfBookFilter) ([]domainbook.ShelfBook, error) {
	if err := r.ensureDB(); err != nil {
		return nil, err
	}

	db := r.db.WithContext(ctx)
	query := db.Model(&readingBookDO{}).Where("user_id = ?", filter.UserID)

	if filter.Status != "" {
		query = query.Where("shelf_status = ?", string(filter.Status))
	}
	if filter.Keyword != "" {
		like := "%" + escapeLikePattern(strings.ToLower(filter.Keyword)) + "%"
		query = query.Where("(LOWER(title) LIKE ? ESCAPE '\\\\' OR LOWER(author) LIKE ? ESCAPE '\\\\')", like, like)
	}
	if len(filter.TagIDs) > 0 {
		sub := db.Model(&readingBookTagDO{}).
			Select("book_id").
			Where("tag_id IN ?", filter.TagIDs).
			Group("book_id").
			Having("COUNT(DISTINCT tag_id) = ?", len(filter.TagIDs))
		query = query.Where("book_id IN (?)", sub)
	}

	var rows []readingBookDO
	if err := query.Order("last_read_at DESC, created_at DESC, id DESC").Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("list reading books: %w", err)
	}
	if len(rows) == 0 {
		return []domainbook.ShelfBook{}, nil
	}

	bookIDs := make([]string, 0, len(rows))
	for _, row := range rows {
		bookIDs = append(bookIDs, row.BookID)
	}
	tagsByBookID, err := r.loadTagsByBookIDs(ctx, filter.UserID, bookIDs)
	if err != nil {
		return nil, err
	}
	countsByBookID, err := r.loadFragmentCountsByBookIDs(ctx, filter.UserID, bookIDs)
	if err != nil {
		return nil, err
	}

	books := make([]domainbook.ShelfBook, 0, len(rows))
	for _, row := range rows {
		book, err := toDomainShelfBook(row, tagsByBookID[row.BookID])
		if err != nil {
			return nil, err
		}
		book.FragmentCount = countsByBookID[row.BookID]
		books = append(books, book)
	}
	return books, nil
}

// CountBooksByStatus 统计指定用户书架各状态（all / reading / finished）全局书籍数。
func (r *ReadingShelfRepository) CountBooksByStatus(ctx context.Context, userID string) (domainbook.ShelfStatusCounts, error) {
	if err := r.ensureDB(); err != nil {
		return domainbook.ShelfStatusCounts{}, err
	}

	type statusCountRow struct {
		ShelfStatus string `gorm:"column:shelf_status"`
		Cnt         int    `gorm:"column:cnt"`
	}
	var rows []statusCountRow
	if err := r.db.WithContext(ctx).
		Model(&readingBookDO{}).
		Select("shelf_status, COUNT(*) AS cnt").
		Where("user_id = ?", userID).
		Group("shelf_status").
		Find(&rows).Error; err != nil {
		return domainbook.ShelfStatusCounts{}, fmt.Errorf("count reading books by status: %w", err)
	}

	var counts domainbook.ShelfStatusCounts
	for _, row := range rows {
		switch domainbook.BookStatus(row.ShelfStatus) {
		case domainbook.BookStatusReading:
			counts.Reading += row.Cnt
		case domainbook.BookStatusFinished:
			counts.Finished += row.Cnt
		}
		counts.All += row.Cnt
	}
	return counts, nil
}

// ListInShelfSourceBookIDs 查询用户在指定外部来源下已入架的 source_book_id 集合。
func (r *ReadingShelfRepository) ListInShelfSourceBookIDs(ctx context.Context, userID string, source domainbook.BookSource) (map[string]struct{}, error) {
	if err := r.ensureDB(); err != nil {
		return nil, err
	}

	var ids []string
	if err := r.db.WithContext(ctx).
		Model(&readingBookDO{}).
		Where("user_id = ? AND source = ?", userID, string(source)).
		Pluck("source_book_id", &ids).Error; err != nil {
		return nil, fmt.Errorf("list in-shelf source_book_ids: %w", err)
	}

	out := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		out[id] = struct{}{}
	}
	return out, nil
}

// ListReadingBooksForProgress 查询用户书架中处于在读状态的书籍，按 last_read_at DESC, created_at DESC 排序。
// limit > 0 时截取前 limit 本（供首页进度展示），limit <= 0 时返回全部在读书（供定时进度同步）。
func (r *ReadingShelfRepository) ListReadingBooksForProgress(ctx context.Context, userID string, limit int) ([]domainbook.ShelfBook, error) {
	if err := r.ensureDB(); err != nil {
		return nil, err
	}

	query := r.db.WithContext(ctx).
		Model(&readingBookDO{}).
		Where("user_id = ? AND shelf_status = ?", userID, string(domainbook.BookStatusReading)).
		Order("last_read_at DESC, created_at DESC, id DESC")
	if limit > 0 {
		query = query.Limit(limit)
	}

	var rows []readingBookDO
	if err := query.Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("list reading books for progress: %w", err)
	}

	books := make([]domainbook.ShelfBook, 0, len(rows))
	for _, row := range rows {
		book, err := toDomainShelfBook(row, nil)
		if err != nil {
			return nil, err
		}
		books = append(books, book)
	}
	return books, nil
}

// GetBookByID 按 (user_id, book_id) 查询单本书架记录及其关联标签。
func (r *ReadingShelfRepository) GetBookByID(ctx context.Context, userID string, bookID string) (*domainbook.ShelfBook, error) {
	if err := r.ensureDB(); err != nil {
		return nil, err
	}

	var row readingBookDO
	if err := r.db.WithContext(ctx).
		Where("user_id = ? AND book_id = ?", userID, bookID).
		First(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domainbook.ErrBookNotFound
		}
		return nil, fmt.Errorf("query reading book by book_id: %w", err)
	}

	tagsByBookID, err := r.loadTagsByBookIDs(ctx, userID, []string{row.BookID})
	if err != nil {
		return nil, err
	}
	countsByBookID, err := r.loadFragmentCountsByBookIDs(ctx, userID, []string{row.BookID})
	if err != nil {
		return nil, err
	}
	book, err := toDomainShelfBook(row, tagsByBookID[row.BookID])
	if err != nil {
		return nil, err
	}
	book.FragmentCount = countsByBookID[row.BookID]
	return &book, nil
}

func (r *ReadingShelfRepository) loadFragmentCountsByBookIDs(
	ctx context.Context,
	userID string,
	bookIDs []string,
) (map[string]int, error) {
	if len(bookIDs) == 0 {
		return nil, nil
	}
	type countRow struct {
		BookID string `gorm:"column:book_id"`
		Cnt    int    `gorm:"column:cnt"`
	}
	var rows []countRow
	if err := r.db.WithContext(ctx).
		Model(&readingNoteDO{}).
		Select("book_id, COUNT(*) AS cnt").
		Where("user_id = ? AND book_id IN ? AND deleted_at IS NULL", userID, bookIDs).
		Group("book_id").
		Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("count reading notes by book: %w", err)
	}
	counts := make(map[string]int, len(rows))
	for _, row := range rows {
		counts[row.BookID] = row.Cnt
	}
	return counts, nil
}

// CreateBook 插入新的书架书籍记录，唯一索引冲突映射为 ErrBookAlreadyInShelf。
func (r *ReadingShelfRepository) CreateBook(ctx context.Context, book *domainbook.ShelfBook) error {
	if err := r.ensureDB(); err != nil {
		return err
	}
	if book == nil {
		return domainbook.ErrInvalidShelfBook
	}

	row := toReadingBookDO(book)
	if err := r.db.WithContext(ctx).Create(&row).Error; err != nil {
		if isDuplicateKeyError(err) {
			return domainbook.ErrBookAlreadyInShelf
		}
		return fmt.Errorf("insert reading book: %w", err)
	}
	book.ID = row.ID
	return nil
}

// UpdateShelfStatus 更新指定书籍的书架伴读状态。
func (r *ReadingShelfRepository) UpdateShelfStatus(ctx context.Context, userID string, bookID string, status domainbook.BookStatus, updatedAt time.Time) error {
	if err := r.ensureDB(); err != nil {
		return err
	}

	res := r.db.WithContext(ctx).
		Model(&readingBookDO{}).
		Where("user_id = ? AND book_id = ?", userID, bookID).
		Updates(map[string]any{
			"shelf_status": string(status),
			"updated_at":   updatedAt.UTC(),
		})
	if res.Error != nil {
		return fmt.Errorf("update reading book shelf status: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		var cnt int64
		if err := r.db.WithContext(ctx).
			Model(&readingBookDO{}).
			Where("user_id = ? AND book_id = ?", userID, bookID).
			Count(&cnt).Error; err != nil {
			return fmt.Errorf("check reading book existence after status update: %w", err)
		}
		if cnt == 0 {
			return domainbook.ErrBookNotFound
		}
	}
	return nil
}

// UpdateReadingGoal 更新指定书籍的阅读目标/动机。
func (r *ReadingShelfRepository) UpdateReadingGoal(ctx context.Context, userID string, bookID string, readingGoal string, updatedAt time.Time) error {
	if err := r.ensureDB(); err != nil {
		return err
	}

	res := r.db.WithContext(ctx).
		Model(&readingBookDO{}).
		Where("user_id = ? AND book_id = ?", userID, bookID).
		Updates(map[string]any{
			"reading_goal": readingGoal,
			"updated_at":   updatedAt.UTC(),
		})
	if res.Error != nil {
		return fmt.Errorf("update reading book goal: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		var cnt int64
		if err := r.db.WithContext(ctx).
			Model(&readingBookDO{}).
			Where("user_id = ? AND book_id = ?", userID, bookID).
			Count(&cnt).Error; err != nil {
			return fmt.Errorf("check reading book existence after goal update: %w", err)
		}
		if cnt == 0 {
			return domainbook.ErrBookNotFound
		}
	}
	return nil
}

// ReplaceBookTags 在事务内校验书籍与全部目标标签归属当前用户，随后全量替换关联记录。
func (r *ReadingShelfRepository) ReplaceBookTags(ctx context.Context, userID string, bookID string, tagIDs []string, now time.Time) error {
	if err := r.ensureDB(); err != nil {
		return err
	}

	utcNow := now.UTC()
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var bookCount int64
		if err := tx.Model(&readingBookDO{}).
			Where("user_id = ? AND book_id = ?", userID, bookID).
			Count(&bookCount).Error; err != nil {
			return fmt.Errorf("check reading book ownership: %w", err)
		}
		if bookCount == 0 {
			return domainbook.ErrBookNotFound
		}

		if len(tagIDs) > 0 {
			var validTagCount int64
			if err := tx.Model(&readingTagDO{}).
				Where("user_id = ? AND tag_id IN ?", userID, tagIDs).
				Count(&validTagCount).Error; err != nil {
				return fmt.Errorf("check reading tags ownership: %w", err)
			}
			if int(validTagCount) != len(tagIDs) {
				return domainbook.ErrTagNotFound
			}
		}

		if err := tx.Where("book_id = ?", bookID).Delete(&readingBookTagDO{}).Error; err != nil {
			return fmt.Errorf("clear book tag relations: %w", err)
		}

		if len(tagIDs) > 0 {
			relRows := make([]readingBookTagDO, 0, len(tagIDs))
			for _, tagID := range tagIDs {
				relRows = append(relRows, readingBookTagDO{
					BookID:    bookID,
					TagID:     tagID,
					CreatedAt: utcNow,
				})
			}
			if err := tx.Create(&relRows).Error; err != nil {
				return fmt.Errorf("insert book tag relations: %w", err)
			}
		}

		if err := tx.Model(&readingBookDO{}).
			Where("user_id = ? AND book_id = ?", userID, bookID).
			Update("updated_at", utcNow).Error; err != nil {
			return fmt.Errorf("touch reading book updated_at: %w", err)
		}
		return nil
	})
}

// DeleteBook 在事务内硬删除书架书籍及其全部标签关联与核心概念。
func (r *ReadingShelfRepository) DeleteBook(ctx context.Context, userID string, bookID string) error {
	if err := r.ensureDB(); err != nil {
		return err
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Where("user_id = ? AND book_id = ?", userID, bookID).Delete(&readingBookDO{})
		if res.Error != nil {
			return fmt.Errorf("delete reading book: %w", res.Error)
		}
		if res.RowsAffected == 0 {
			return domainbook.ErrBookNotFound
		}
		if err := tx.Where("book_id = ?", bookID).Delete(&readingBookTagDO{}).Error; err != nil {
			return fmt.Errorf("delete reading book tag relations: %w", err)
		}
		if err := tx.Where("book_id = ?", bookID).Delete(&readingBookConceptDO{}).Error; err != nil {
			return fmt.Errorf("delete reading book concepts: %w", err)
		}
		if err := tx.Where("book_id = ?", bookID).Delete(&readingBookMindmapDO{}).Error; err != nil {
			return fmt.Errorf("delete reading book mindmap: %w", err)
		}
		if err := tx.Where("book_id = ?", bookID).Delete(&readingNoteMindmapLinkDO{}).Error; err != nil {
			return fmt.Errorf("delete reading note mindmap links: %w", err)
		}
		if err := tx.Where("book_id = ?", bookID).Delete(&readingNoteDO{}).Error; err != nil {
			return fmt.Errorf("delete reading notes: %w", err)
		}
		if err := tx.Where("book_id = ?", bookID).Delete(&readingNoteHeadingDO{}).Error; err != nil {
			return fmt.Errorf("delete reading note headings: %w", err)
		}
		if err := tx.Where("book_id = ?", bookID).Delete(&readingNoteFolderDO{}).Error; err != nil {
			return fmt.Errorf("delete reading note folders: %w", err)
		}
		return nil
	})
}

// ListConcepts 按创建时间升序查询指定书籍的全部核心概念。
func (r *ReadingShelfRepository) ListConcepts(ctx context.Context, userID string, bookID string) ([]domainbook.BookConcept, error) {
	if err := r.ensureDB(); err != nil {
		return nil, err
	}

	var rows []readingBookConceptDO
	if err := r.db.WithContext(ctx).
		Where("user_id = ? AND book_id = ?", userID, bookID).
		Order("created_at ASC, id ASC").
		Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("list reading book concepts: %w", err)
	}
	concepts := make([]domainbook.BookConcept, 0, len(rows))
	for _, row := range rows {
		concept, err := toDomainBookConcept(row)
		if err != nil {
			return nil, err
		}
		concepts = append(concepts, concept)
	}
	return concepts, nil
}

// CreateConcept 插入书籍核心概念记录，同名冲突映射为 ErrConceptAlreadyExists。
func (r *ReadingShelfRepository) CreateConcept(ctx context.Context, concept *domainbook.BookConcept) error {
	if err := r.ensureDB(); err != nil {
		return err
	}
	if concept == nil {
		return domainbook.ErrInvalidBookConcept
	}

	row := toReadingBookConceptDO(concept)
	if err := r.db.WithContext(ctx).Create(&row).Error; err != nil {
		if isDuplicateKeyError(err) {
			return domainbook.ErrConceptAlreadyExists
		}
		return fmt.Errorf("insert reading book concept: %w", err)
	}
	concept.ID = row.ID
	return nil
}

// UpdateConcept 更新指定书籍核心概念，同名冲突映射为 ErrConceptAlreadyExists。
func (r *ReadingShelfRepository) UpdateConcept(
	ctx context.Context,
	userID string,
	bookID string,
	conceptID string,
	name string,
	description string,
	updatedAt time.Time,
) (*domainbook.BookConcept, error) {
	if err := r.ensureDB(); err != nil {
		return nil, err
	}

	res := r.db.WithContext(ctx).
		Model(&readingBookConceptDO{}).
		Where("user_id = ? AND book_id = ? AND concept_id = ?", userID, bookID, conceptID).
		Updates(map[string]any{
			"name":        name,
			"description": description,
			"updated_at":  updatedAt.UTC(),
		})
	if res.Error != nil {
		if isDuplicateKeyError(res.Error) {
			return nil, domainbook.ErrConceptAlreadyExists
		}
		return nil, fmt.Errorf("update reading book concept: %w", res.Error)
	}

	var row readingBookConceptDO
	if err := r.db.WithContext(ctx).
		Where("user_id = ? AND book_id = ? AND concept_id = ?", userID, bookID, conceptID).
		First(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domainbook.ErrConceptNotFound
		}
		return nil, fmt.Errorf("reload updated reading book concept: %w", err)
	}
	concept, err := toDomainBookConcept(row)
	if err != nil {
		return nil, err
	}
	return &concept, nil
}

// DeleteConcept 硬删除指定书籍核心概念。
func (r *ReadingShelfRepository) DeleteConcept(ctx context.Context, userID string, bookID string, conceptID string) error {
	if err := r.ensureDB(); err != nil {
		return err
	}

	res := r.db.WithContext(ctx).
		Where("user_id = ? AND book_id = ? AND concept_id = ?", userID, bookID, conceptID).
		Delete(&readingBookConceptDO{})
	if res.Error != nil {
		return fmt.Errorf("delete reading book concept: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return domainbook.ErrConceptNotFound
	}
	return nil
}

// BatchUpdateWeReadProgress 在事务内批量回写微信读书同步的进度、阅读时间与微信读书侧状态（绝不触碰 shelf_status）。
func (r *ReadingShelfRepository) BatchUpdateWeReadProgress(ctx context.Context, userID string, updates []domainbook.ShelfBookProgressUpdate) error {
	if err := r.ensureDB(); err != nil {
		return err
	}
	if len(updates) == 0 {
		return nil
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, upd := range updates {
			progress := upd.Progress
			if progress < 0 {
				progress = 0
			} else if progress > 100 {
				progress = 100
			}
			if err := tx.Model(&readingBookDO{}).
				Where("user_id = ? AND book_id = ?", userID, upd.BookID).
				Updates(map[string]any{
					"progress":      uint8(progress),
					"last_read_at":  domainbook.NormalizeLastReadAt(upd.LastReadAt),
					"source_status": string(upd.SourceStatus),
					"updated_at":    upd.UpdatedAt.UTC(),
				}).Error; err != nil {
				return fmt.Errorf("update weread progress for book %q: %w", upd.BookID, err)
			}
		}
		return nil
	})
}

// ListTags 查询当前用户全部自定义书架标签及各自关联的书籍数量。
func (r *ReadingShelfRepository) ListTags(ctx context.Context, userID string) ([]domainbook.ShelfTag, error) {
	if err := r.ensureDB(); err != nil {
		return nil, err
	}

	var rows []readingTagDO
	if err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at ASC, id ASC").
		Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("list reading tags: %w", err)
	}
	if len(rows) == 0 {
		return []domainbook.ShelfTag{}, nil
	}

	tagIDs := make([]string, 0, len(rows))
	for _, row := range rows {
		tagIDs = append(tagIDs, row.TagID)
	}
	countsByTagID, err := r.loadBookCountsByTagIDs(ctx, tagIDs)
	if err != nil {
		return nil, err
	}

	tags := make([]domainbook.ShelfTag, 0, len(rows))
	for _, row := range rows {
		tag, err := toDomainShelfTag(row, countsByTagID[row.TagID])
		if err != nil {
			return nil, err
		}
		tags = append(tags, tag)
	}
	return tags, nil
}

// CreateTag 创建自定义书架标签，同名冲突映射为 ErrTagAlreadyExists。
func (r *ReadingShelfRepository) CreateTag(ctx context.Context, tag *domainbook.ShelfTag) error {
	if err := r.ensureDB(); err != nil {
		return err
	}
	if tag == nil {
		return domainbook.ErrInvalidShelfTag
	}

	row := toReadingTagDO(tag)
	if err := r.db.WithContext(ctx).Create(&row).Error; err != nil {
		if isDuplicateKeyError(err) {
			return domainbook.ErrTagAlreadyExists
		}
		return fmt.Errorf("insert reading tag: %w", err)
	}
	tag.ID = row.ID
	return nil
}

// RenameTag 重命名指定自定义标签，同名冲突映射为 ErrTagAlreadyExists。
func (r *ReadingShelfRepository) RenameTag(ctx context.Context, userID string, tagID string, name string, updatedAt time.Time) (*domainbook.ShelfTag, error) {
	if err := r.ensureDB(); err != nil {
		return nil, err
	}

	res := r.db.WithContext(ctx).
		Model(&readingTagDO{}).
		Where("user_id = ? AND tag_id = ?", userID, tagID).
		Updates(map[string]any{
			"name":       name,
			"updated_at": updatedAt.UTC(),
		})
	if res.Error != nil {
		if isDuplicateKeyError(res.Error) {
			return nil, domainbook.ErrTagAlreadyExists
		}
		return nil, fmt.Errorf("rename reading tag: %w", res.Error)
	}

	var row readingTagDO
	if err := r.db.WithContext(ctx).
		Where("user_id = ? AND tag_id = ?", userID, tagID).
		First(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domainbook.ErrTagNotFound
		}
		return nil, fmt.Errorf("reload renamed reading tag: %w", err)
	}
	countsByTagID, err := r.loadBookCountsByTagIDs(ctx, []string{row.TagID})
	if err != nil {
		return nil, err
	}
	tag, err := toDomainShelfTag(row, countsByTagID[row.TagID])
	if err != nil {
		return nil, err
	}
	return &tag, nil
}

// DeleteTag 在事务内硬删除标签及其关联记录，绝不影响书籍。
func (r *ReadingShelfRepository) DeleteTag(ctx context.Context, userID string, tagID string) error {
	if err := r.ensureDB(); err != nil {
		return err
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Where("user_id = ? AND tag_id = ?", userID, tagID).Delete(&readingTagDO{})
		if res.Error != nil {
			return fmt.Errorf("delete reading tag: %w", res.Error)
		}
		if res.RowsAffected == 0 {
			return domainbook.ErrTagNotFound
		}
		if err := tx.Where("tag_id = ?", tagID).Delete(&readingBookTagDO{}).Error; err != nil {
			return fmt.Errorf("delete reading tag relations: %w", err)
		}
		return nil
	})
}

func (r *ReadingShelfRepository) loadTagsByBookIDs(ctx context.Context, userID string, bookIDs []string) (map[string][]domainbook.ShelfTag, error) {
	result := make(map[string][]domainbook.ShelfTag, len(bookIDs))
	if len(bookIDs) == 0 {
		return result, nil
	}

	var rels []readingBookTagDO
	if err := r.db.WithContext(ctx).
		Where("book_id IN ?", bookIDs).
		Order("id ASC").
		Find(&rels).Error; err != nil {
		return nil, fmt.Errorf("load book tag relations: %w", err)
	}
	if len(rels) == 0 {
		return result, nil
	}

	tagIDSet := make(map[string]struct{}, len(rels))
	tagIDs := make([]string, 0, len(rels))
	for _, rel := range rels {
		if _, exists := tagIDSet[rel.TagID]; !exists {
			tagIDSet[rel.TagID] = struct{}{}
			tagIDs = append(tagIDs, rel.TagID)
		}
	}

	var tagRows []readingTagDO
	if err := r.db.WithContext(ctx).
		Where("user_id = ? AND tag_id IN ?", userID, tagIDs).
		Find(&tagRows).Error; err != nil {
		return nil, fmt.Errorf("load reading tags for books: %w", err)
	}

	tagByID := make(map[string]domainbook.ShelfTag, len(tagRows))
	for _, row := range tagRows {
		tag, err := toDomainShelfTag(row, 0)
		if err != nil {
			return nil, err
		}
		tagByID[row.TagID] = tag
	}

	for _, rel := range rels {
		if tag, ok := tagByID[rel.TagID]; ok {
			result[rel.BookID] = append(result[rel.BookID], tag)
		}
	}
	return result, nil
}

func (r *ReadingShelfRepository) loadBookCountsByTagIDs(ctx context.Context, tagIDs []string) (map[string]int, error) {
	out := make(map[string]int, len(tagIDs))
	if len(tagIDs) == 0 {
		return out, nil
	}

	type tagCountRow struct {
		TagID string `gorm:"column:tag_id"`
		Cnt   int    `gorm:"column:cnt"`
	}
	var rows []tagCountRow
	if err := r.db.WithContext(ctx).
		Model(&readingBookTagDO{}).
		Select("tag_id, COUNT(*) AS cnt").
		Where("tag_id IN ?", tagIDs).
		Group("tag_id").
		Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("count books by tag_id: %w", err)
	}
	for _, row := range rows {
		out[row.TagID] = row.Cnt
	}
	return out, nil
}

func escapeLikePattern(raw string) string {
	replacer := strings.NewReplacer(
		`\`, `\\`,
		`%`, `\%`,
		`_`, `\_`,
	)
	return replacer.Replace(raw)
}
