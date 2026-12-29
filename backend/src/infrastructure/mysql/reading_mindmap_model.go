package mysql

import (
	"encoding/json"
	"fmt"
	"time"

	domainnote "github.com/shanglihong/wasteland/backend/src/domain/reading/note"
)

// readingBookMindmapDO 为 reading_book_mindmaps 表的物理落库模型（DO），仅在包内使用，不对外导出。
type readingBookMindmapDO struct {
	ID        uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	BookID    string    `gorm:"column:book_id;type:varchar(64);not null;uniqueIndex:uk_book_id"`
	UserID    string    `gorm:"column:user_id;type:varchar(64);not null;index:idx_user_updated"`
	Version   uint32    `gorm:"column:version;type:int unsigned;not null;default:1"`
	NodeCount uint32    `gorm:"column:node_count;type:int unsigned;not null;default:1"`
	DataJSON  string    `gorm:"column:data_json;type:json;not null"`
	CreatedAt time.Time `gorm:"column:created_at;type:datetime(3);not null"`
	UpdatedAt time.Time `gorm:"column:updated_at;type:datetime(3);not null;index:idx_user_updated"`
}

func (readingBookMindmapDO) TableName() string {
	return "reading_book_mindmaps"
}

func toDomainBookMindmap(row readingBookMindmapDO) (*domainnote.BookMindmap, error) {
	mindmap := &domainnote.BookMindmap{
		ID:        row.ID,
		BookID:    row.BookID,
		UserID:    row.UserID,
		Version:   row.Version,
		NodeCount: int(row.NodeCount),
		DataJSON:  json.RawMessage(row.DataJSON),
		CreatedAt: row.CreatedAt.UTC(),
		UpdatedAt: row.UpdatedAt.UTC(),
	}
	if err := mindmap.Validate(); err != nil {
		return nil, fmt.Errorf("corrupted reading_book_mindmaps record (book_id=%q): %s", row.BookID, err.Error())
	}
	return mindmap, nil
}
