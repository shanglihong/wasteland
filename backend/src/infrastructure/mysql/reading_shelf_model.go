package mysql

import (
	"fmt"
	"time"

	domainbook "github.com/shanglihong/wasteland/backend/src/domain/reading/book"
)

// readingBookDO 为 reading_books 表的物理落库模型（DO），仅在包内使用，不对外导出。
type readingBookDO struct {
	ID           uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	BookID       string    `gorm:"column:book_id;type:varchar(64);not null;uniqueIndex:uk_book_id"`
	UserID       string    `gorm:"column:user_id;type:varchar(64);not null;uniqueIndex:uk_user_source_book;index:idx_user_shelf_status"`
	Source       string    `gorm:"column:source;type:varchar(32);not null;uniqueIndex:uk_user_source_book"`
	SourceBookID string    `gorm:"column:source_book_id;type:varchar(64);not null;uniqueIndex:uk_user_source_book"`
	Title        string    `gorm:"column:title;type:varchar(255);not null"`
	Author       string    `gorm:"column:author;type:varchar(255);not null"`
	Cover        string    `gorm:"column:cover;type:varchar(512);not null"`
	Genre        string    `gorm:"column:genre;type:varchar(64);not null"`
	URL          string    `gorm:"column:url;type:varchar(512);not null"`
	ReadingGoal  string    `gorm:"column:reading_goal;type:varchar(500);not null"`
	Progress     uint8     `gorm:"column:progress;type:tinyint unsigned;not null"`
	LastReadAt   time.Time `gorm:"column:last_read_at;type:datetime(3);not null;index:idx_user_shelf_status"`
	WeReadStatus string    `gorm:"column:weread_status;type:varchar(16);not null"`
	ShelfStatus  string    `gorm:"column:shelf_status;type:varchar(16);not null;index:idx_user_shelf_status"`
	CreatedAt    time.Time `gorm:"column:created_at;type:datetime(3);not null;index:idx_user_shelf_status"`
	UpdatedAt    time.Time `gorm:"column:updated_at;type:datetime(3);not null"`
}

func (readingBookDO) TableName() string {
	return "reading_books"
}

// readingTagDO 为 reading_tags 表的物理落库模型（DO），仅在包内使用，不对外导出。
type readingTagDO struct {
	ID        uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	TagID     string    `gorm:"column:tag_id;type:varchar(64);not null;uniqueIndex:uk_tag_id"`
	UserID    string    `gorm:"column:user_id;type:varchar(64);not null;uniqueIndex:uk_user_name"`
	Name      string    `gorm:"column:name;type:varchar(64);not null;uniqueIndex:uk_user_name"`
	CreatedAt time.Time `gorm:"column:created_at;type:datetime(3);not null"`
	UpdatedAt time.Time `gorm:"column:updated_at;type:datetime(3);not null"`
}

func (readingTagDO) TableName() string {
	return "reading_tags"
}

// readingBookTagDO 为 reading_book_tags 表的物理落库模型（DO），仅在包内使用，不对外导出。
type readingBookTagDO struct {
	ID        uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	BookID    string    `gorm:"column:book_id;type:varchar(64);not null;uniqueIndex:uk_book_tag"`
	TagID     string    `gorm:"column:tag_id;type:varchar(64);not null;uniqueIndex:uk_book_tag;index:idx_tag_id"`
	CreatedAt time.Time `gorm:"column:created_at;type:datetime(3);not null"`
}

func (readingBookTagDO) TableName() string {
	return "reading_book_tags"
}

// readingBookConceptDO 为 reading_book_concepts 表的物理落库模型（DO），仅在包内使用，不对外导出。
type readingBookConceptDO struct {
	ID          uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	ConceptID   string    `gorm:"column:concept_id;type:varchar(64);not null;uniqueIndex:uk_concept_id"`
	BookID      string    `gorm:"column:book_id;type:varchar(64);not null;uniqueIndex:uk_book_name;index:idx_user_book_created"`
	UserID      string    `gorm:"column:user_id;type:varchar(64);not null;index:idx_user_book_created"`
	Name        string    `gorm:"column:name;type:varchar(64);not null;uniqueIndex:uk_book_name"`
	Description string    `gorm:"column:description;type:varchar(512);not null"`
	CreatedAt   time.Time `gorm:"column:created_at;type:datetime(3);not null;index:idx_user_book_created"`
	UpdatedAt   time.Time `gorm:"column:updated_at;type:datetime(3);not null"`
}

func (readingBookConceptDO) TableName() string {
	return "reading_book_concepts"
}

func toReadingBookDO(b *domainbook.ShelfBook) readingBookDO {
	progress := b.Progress
	if progress < 0 {
		progress = 0
	} else if progress > 100 {
		progress = 100
	}
	return readingBookDO{
		ID:           b.ID,
		BookID:       b.BookID,
		UserID:       b.UserID,
		Source:       string(b.Source),
		SourceBookID: b.SourceBookID,
		Title:        b.Title,
		Author:       b.Author,
		Cover:        b.Cover,
		Genre:        b.Genre,
		URL:          b.URL,
		ReadingGoal:  b.ReadingGoal,
		Progress:     uint8(progress),
		LastReadAt:   domainbook.NormalizeLastReadAt(b.LastReadAt),
		WeReadStatus: string(b.WeReadStatus),
		ShelfStatus:  string(b.ShelfStatus),
		CreatedAt:    b.CreatedAt.UTC(),
		UpdatedAt:    b.UpdatedAt.UTC(),
	}
}

func toDomainShelfBook(row readingBookDO, tags []domainbook.ShelfTag) (domainbook.ShelfBook, error) {
	source, ok := domainbook.ParseBookSource(row.Source)
	if !ok {
		return domainbook.ShelfBook{}, fmt.Errorf("corrupted reading_books record (book_id=%q): unsupported source %q", row.BookID, row.Source)
	}
	wereadStatus, ok := domainbook.ParseBookStatus(row.WeReadStatus)
	if !ok {
		return domainbook.ShelfBook{}, fmt.Errorf("corrupted reading_books record (book_id=%q): unsupported weread_status %q", row.BookID, row.WeReadStatus)
	}
	shelfStatus, ok := domainbook.ParseBookStatus(row.ShelfStatus)
	if !ok {
		return domainbook.ShelfBook{}, fmt.Errorf("corrupted reading_books record (book_id=%q): unsupported shelf_status %q", row.BookID, row.ShelfStatus)
	}
	if tags == nil {
		tags = []domainbook.ShelfTag{}
	}
	book := domainbook.ShelfBook{
		ID:           row.ID,
		BookID:       row.BookID,
		UserID:       row.UserID,
		Source:       source,
		SourceBookID: row.SourceBookID,
		Title:        row.Title,
		Author:       row.Author,
		Cover:        row.Cover,
		Genre:        row.Genre,
		URL:          row.URL,
		ReadingGoal:  row.ReadingGoal,
		Progress:     int(row.Progress),
		LastReadAt:   domainbook.NormalizeLastReadAt(row.LastReadAt),
		WeReadStatus: wereadStatus,
		ShelfStatus:  shelfStatus,
		Tags:         tags,
		CreatedAt:    row.CreatedAt.UTC(),
		UpdatedAt:    row.UpdatedAt.UTC(),
	}
	if err := book.Validate(); err != nil {
		return domainbook.ShelfBook{}, fmt.Errorf("corrupted reading_books record (book_id=%q): %s", row.BookID, err.Error())
	}
	return book, nil
}

func toReadingTagDO(t *domainbook.ShelfTag) readingTagDO {
	return readingTagDO{
		ID:        t.ID,
		TagID:     t.TagID,
		UserID:    t.UserID,
		Name:      t.Name,
		CreatedAt: t.CreatedAt.UTC(),
		UpdatedAt: t.UpdatedAt.UTC(),
	}
}

func toDomainShelfTag(row readingTagDO, bookCount int) (domainbook.ShelfTag, error) {
	tag := domainbook.ShelfTag{
		ID:        row.ID,
		TagID:     row.TagID,
		UserID:    row.UserID,
		Name:      row.Name,
		BookCount: bookCount,
		CreatedAt: row.CreatedAt.UTC(),
		UpdatedAt: row.UpdatedAt.UTC(),
	}
	if err := tag.Validate(); err != nil {
		return domainbook.ShelfTag{}, fmt.Errorf("corrupted reading_tags record (tag_id=%q): %s", row.TagID, err.Error())
	}
	return tag, nil
}

func toReadingBookConceptDO(c *domainbook.BookConcept) readingBookConceptDO {
	return readingBookConceptDO{
		ID:          c.ID,
		ConceptID:   c.ConceptID,
		BookID:      c.BookID,
		UserID:      c.UserID,
		Name:        c.Name,
		Description: c.Description,
		CreatedAt:   c.CreatedAt.UTC(),
		UpdatedAt:   c.UpdatedAt.UTC(),
	}
}

func toDomainBookConcept(row readingBookConceptDO) (domainbook.BookConcept, error) {
	concept := domainbook.BookConcept{
		ID:          row.ID,
		ConceptID:   row.ConceptID,
		BookID:      row.BookID,
		UserID:      row.UserID,
		Name:        row.Name,
		Description: row.Description,
		CreatedAt:   row.CreatedAt.UTC(),
		UpdatedAt:   row.UpdatedAt.UTC(),
	}
	if err := concept.Validate(); err != nil {
		return domainbook.BookConcept{}, fmt.Errorf("corrupted reading_book_concepts record (concept_id=%q): %s", row.ConceptID, err.Error())
	}
	return concept, nil
}
