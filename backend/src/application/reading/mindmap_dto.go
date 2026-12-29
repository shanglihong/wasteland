package reading

import "encoding/json"

// GetBookMindmapRequest 定义获取书籍全局思维导图请求。
type GetBookMindmapRequest struct {
	BookID string `json:"-"`
}

// SaveBookMindmapRequest 定义保存书籍全局思维导图请求（支持乐观锁与强制覆盖）。
type SaveBookMindmapRequest struct {
	BookID  string          `json:"-"`
	Version uint32          `json:"version"`
	Force   bool            `json:"force"`
	Data    json.RawMessage `json:"data"`
}

// BookMindmapDTO 定义书籍全局思维导图对外响应结构。
type BookMindmapDTO struct {
	BookID    string          `json:"bookId"`
	Version   uint32          `json:"version"`
	NodeCount int             `json:"nodeCount"`
	Data      json.RawMessage `json:"data"`
	UpdatedAt string          `json:"updatedAt,omitempty"`
}
