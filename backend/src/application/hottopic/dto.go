package hottopic

// GetSnapshotRequest 定义获取热点榜单快照的空请求体。
type GetSnapshotRequest struct{}

// RefreshSnapshotRequest 定义定时任务触发热点榜单刷新的空请求体。
type RefreshSnapshotRequest struct{}

// RefreshSnapshotResponse 表示定时任务触发刷新成功后的摘要结果。
type RefreshSnapshotResponse struct {
	UpdatedAt string `json:"updatedAt"`
	ItemCount int    `json:"itemCount"`
}

// CategoryDTO 表示面向协议层的分类元数据。
type CategoryDTO struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// SignalDTO 表示面向协议层的变化信号标签。
type SignalDTO struct {
	Type  string `json:"type"`
	Label string `json:"label"`
}

// TopicItemDTO 表示面向协议层的热点榜单条目。
type TopicItemDTO struct {
	ID          string     `json:"id"`
	CategoryID  string     `json:"categoryId"`
	Rank        int        `json:"rank"`
	Title       string     `json:"title"`
	Source      string     `json:"source"`
	HeatLabel   string     `json:"heatLabel,omitempty"`
	PublishedAt string     `json:"publishedAt,omitempty"`
	Summary     string     `json:"summary,omitempty"`
	Signal      *SignalDTO `json:"signal,omitempty"`
	URL         string     `json:"url"`
}

// SnapshotResponse 表示 GET /api/hot-topics 的 data 载荷。
type SnapshotResponse struct {
	UpdatedAt  string         `json:"updatedAt"`
	Categories []CategoryDTO  `json:"categories"`
	Items      []TopicItemDTO `json:"items"`
}
