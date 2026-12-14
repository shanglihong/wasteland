package reading

// GetRanksRequest 定义获取阅读榜单快照的空请求体。
type GetRanksRequest struct{}

// RefreshRanksRequest 定义定时任务触发阅读榜单刷新的空请求体。
type RefreshRanksRequest struct{}

// RefreshRanksResponse 表示定时任务触发阅读榜单刷新成功后的摘要结果。
type RefreshRanksResponse struct {
	UpdatedAt string `json:"updatedAt"`
	ItemCount int    `json:"itemCount"`
}

// RankCategoryDTO 表示面向协议层的阅读榜单分类元数据。
type RankCategoryDTO struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// RankSignalDTO 表示面向协议层的变化信号标签。
type RankSignalDTO struct {
	Type  string `json:"type"`
	Label string `json:"label"`
}

// RankItemDTO 表示面向协议层的阅读榜单展示条目（不含内部 RankIndex）。
type RankItemDTO struct {
	ID          string         `json:"id"`
	BookID      string         `json:"bookId"`
	CategoryID  string         `json:"categoryId"`
	Rank        int            `json:"rank"`
	Title       string         `json:"title"`
	Author      string         `json:"author"`
	Cover       string         `json:"cover,omitempty"`
	Genre       string         `json:"genre,omitempty"`
	RatingLabel string         `json:"ratingLabel,omitempty"`
	Summary     string         `json:"summary,omitempty"`
	Signal      *RankSignalDTO `json:"signal,omitempty"`
	URL         string         `json:"url"`
}

// RankSnapshotResponse 表示 GET /api/reading/ranks 的 data 载荷。
type RankSnapshotResponse struct {
	UpdatedAt  string            `json:"updatedAt"`
	Categories []RankCategoryDTO `json:"categories"`
	Items      []RankItemDTO     `json:"items"`
}
