package mysql

import (
	"time"

	domainnote "github.com/shanglihong/wasteland/backend/src/domain/reading/note"
)

type readingNoteFolderDO struct {
	ID               uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	FolderID         string    `gorm:"column:folder_id;type:varchar(64);not null;uniqueIndex:uk_folder_id"`
	BookID           string    `gorm:"column:book_id;type:varchar(64);not null;uniqueIndex:uk_book_name,priority:1;uniqueIndex:uk_book_source_chapter,priority:1;index:idx_user_book_sort,priority:2"`
	UserID           string    `gorm:"column:user_id;type:varchar(64);not null;index:idx_user_book_sort,priority:1"`
	Name             string    `gorm:"column:name;type:varchar(64);not null;uniqueIndex:uk_book_name,priority:2"`
	SourceChapterRef *string   `gorm:"column:source_chapter_ref;type:varchar(128);default:null;uniqueIndex:uk_book_source_chapter,priority:2"`
	SortOrder        uint32    `gorm:"column:sort_order;not null;default:0;index:idx_user_book_sort,priority:3"`
	CreatedAt        time.Time `gorm:"column:created_at;type:datetime(3);not null"`
	UpdatedAt        time.Time `gorm:"column:updated_at;type:datetime(3);not null"`
}

func (readingNoteFolderDO) TableName() string {
	return "reading_note_folders"
}

type readingNoteHeadingDO struct {
	ID        uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	HeadingID string    `gorm:"column:heading_id;type:varchar(64);not null;uniqueIndex:uk_heading_id"`
	FolderID  string    `gorm:"column:folder_id;type:varchar(64);not null;index:idx_folder_sort,priority:1"`
	BookID    string    `gorm:"column:book_id;type:varchar(64);not null;index:idx_book_id"`
	UserID    string    `gorm:"column:user_id;type:varchar(64);not null"`
	Level     uint8     `gorm:"column:level;not null;index:idx_folder_sort,priority:2"`
	ParentID  string    `gorm:"column:parent_id;type:varchar(64);not null;default:''"`
	Title     string    `gorm:"column:title;type:varchar(128);not null"`
	SortOrder uint32    `gorm:"column:sort_order;not null;default:0;index:idx_folder_sort,priority:3"`
	CreatedAt time.Time `gorm:"column:created_at;type:datetime(3);not null"`
	UpdatedAt time.Time `gorm:"column:updated_at;type:datetime(3);not null"`
}

func (readingNoteHeadingDO) TableName() string {
	return "reading_note_headings"
}

type readingNoteDO struct {
	ID          uint64     `gorm:"column:id;primaryKey;autoIncrement"`
	NoteID      string     `gorm:"column:note_id;type:varchar(64);not null;uniqueIndex:uk_note_id"`
	BookID      string     `gorm:"column:book_id;type:varchar(64);not null;uniqueIndex:uk_book_source_ref,priority:1;index:idx_book_folder_deleted,priority:1;index:idx_user_book_type_deleted,priority:2"`
	UserID      string     `gorm:"column:user_id;type:varchar(64);not null;index:idx_user_book_type_deleted,priority:1"`
	FolderID    string     `gorm:"column:folder_id;type:varchar(64);not null;index:idx_book_folder_deleted,priority:2"`
	HeadingID   string     `gorm:"column:heading_id;type:varchar(64);not null;default:''"`
	ConceptID   string     `gorm:"column:concept_id;type:varchar(64);not null;default:''"`
	Type        string     `gorm:"column:type;type:varchar(24);not null;index:idx_user_book_type_deleted,priority:4"`
	Content     string     `gorm:"column:content;type:text;not null"`
	SourceQuote *string    `gorm:"column:source_quote;type:text;default:null"`
	Location    string     `gorm:"column:location;type:varchar(128);not null;default:''"`
	Source      string     `gorm:"column:source;type:varchar(24);not null;default:'manual';uniqueIndex:uk_book_source_ref,priority:2"`
	SourceRefID *string    `gorm:"column:source_ref_id;type:varchar(128);default:null;uniqueIndex:uk_book_source_ref,priority:3"`
	SourceURL   string     `gorm:"column:source_url;type:varchar(512);not null;default:''"`
	Starred     bool       `gorm:"column:starred;not null;default:false"`
	Answer      *string    `gorm:"column:answer;type:text;default:null"`
	Resolved    bool       `gorm:"column:resolved;not null;default:false"`
	Done        bool       `gorm:"column:done;not null;default:false"`
	EmotionMood string     `gorm:"column:emotion_mood;type:varchar(16);not null;default:''"`
	SortOrder   uint32     `gorm:"column:sort_order;not null;default:0;index:idx_book_folder_deleted,priority:4"`
	DeletedAt   *time.Time `gorm:"column:deleted_at;type:datetime(3);default:null;index:idx_book_folder_deleted,priority:3;index:idx_user_book_type_deleted,priority:3"`
	CreatedAt   time.Time  `gorm:"column:created_at;type:datetime(3);not null"`
	UpdatedAt   time.Time  `gorm:"column:updated_at;type:datetime(3);not null"`
}

func (readingNoteDO) TableName() string {
	return "reading_notes"
}

type readingNoteMindmapLinkDO struct {
	ID        uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	BookID    string    `gorm:"column:book_id;type:varchar(64);not null;index:idx_book_node,priority:1"`
	NoteID    string    `gorm:"column:note_id;type:varchar(64);not null;uniqueIndex:uk_note_node,priority:1"`
	NodeID    string    `gorm:"column:node_id;type:varchar(64);not null;uniqueIndex:uk_note_node,priority:2;index:idx_book_node,priority:2"`
	CreatedAt time.Time `gorm:"column:created_at;type:datetime(3);not null"`
}

func (readingNoteMindmapLinkDO) TableName() string {
	return "reading_note_mindmap_links"
}

func toDomainNoteFolder(row readingNoteFolderDO) domainnote.NoteFolder {
	var chapterRef string
	if row.SourceChapterRef != nil {
		chapterRef = *row.SourceChapterRef
	}
	return domainnote.NoteFolder{
		ID:               row.ID,
		FolderID:         row.FolderID,
		BookID:           row.BookID,
		UserID:           row.UserID,
		Name:             row.Name,
		SourceChapterRef: chapterRef,
		SortOrder:        row.SortOrder,
		CreatedAt:        row.CreatedAt.UTC(),
		UpdatedAt:        row.UpdatedAt.UTC(),
	}
}

func toReadingNoteFolderDO(folder domainnote.NoteFolder) readingNoteFolderDO {
	var chapterRef *string
	if folder.SourceChapterRef != "" {
		val := folder.SourceChapterRef
		chapterRef = &val
	}
	return readingNoteFolderDO{
		ID:               folder.ID,
		FolderID:         folder.FolderID,
		BookID:           folder.BookID,
		UserID:           folder.UserID,
		Name:             folder.Name,
		SourceChapterRef: chapterRef,
		SortOrder:        folder.SortOrder,
		CreatedAt:        folder.CreatedAt.UTC(),
		UpdatedAt:        folder.UpdatedAt.UTC(),
	}
}

func toReadingNoteDO(n domainnote.Note) readingNoteDO {
	var sourceQuote *string
	if n.SourceQuote != "" {
		val := n.SourceQuote
		sourceQuote = &val
	}
	var sourceRefID *string
	if n.SourceRefID != "" {
		val := n.SourceRefID
		sourceRefID = &val
	}
	var answer *string
	if n.Answer != "" {
		val := n.Answer
		answer = &val
	}
	return readingNoteDO{
		ID:          n.ID,
		NoteID:      n.NoteID,
		BookID:      n.BookID,
		UserID:      n.UserID,
		FolderID:    n.FolderID,
		HeadingID:   n.HeadingID,
		ConceptID:   n.ConceptID,
		Type:        string(n.Type),
		Content:     n.Content,
		SourceQuote: sourceQuote,
		Location:    n.Location,
		Source:      string(n.Source),
		SourceRefID: sourceRefID,
		SourceURL:   n.SourceURL,
		Starred:     n.Starred,
		Answer:      answer,
		Resolved:    n.Resolved,
		Done:        n.Done,
		EmotionMood: n.EmotionMood,
		SortOrder:   n.SortOrder,
		CreatedAt:   n.CreatedAt.UTC(),
		UpdatedAt:   n.UpdatedAt.UTC(),
	}
}
