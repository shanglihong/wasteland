package reading

// GetProgressRequest 表示查询当前登录用户个人阅读进度的空请求（身份由 context 会话提供）。
type GetProgressRequest struct{}

// ProgressItemDTO 表示单本在读书籍进度的协议响应对象。
type ProgressItemDTO struct {
	BookID       string `json:"bookId"`
	SourceBookID string `json:"sourceBookId"`
	Title        string `json:"title"`
	Author       string `json:"author,omitempty"`
	Progress     int    `json:"progress"`
	LastReadAt   string `json:"lastReadAt,omitempty"`
	URL          string `json:"url"`
}

// ProgressSnapshotResponse 表示 GET /api/reading/progress 的业务响应体。
type ProgressSnapshotResponse struct {
	UpdatedAt string            `json:"updatedAt,omitempty"`
	Items     []ProgressItemDTO `json:"items"`
}

// RefreshProgressRequest 表示外部定时任务触发个人阅读进度刷新的请求参数。
// UserID 为空时全量刷新全部已绑定微信读书的活跃用户；非空时仅定向刷新该用户。
type RefreshProgressRequest struct {
	UserID string `json:"-"`
}

// RefreshProgressResponse 表示 POST /schedulers/reading/progress/refresh 的业务响应体。
type RefreshProgressResponse struct {
	UpdatedAt       string `json:"updatedAt"`
	TotalUsers      int    `json:"totalUsers"`
	SucceededUsers  int    `json:"succeededUsers"`
	KeyInvalidUsers int    `json:"keyInvalidUsers"`
	FailedUsers     int    `json:"failedUsers"`
}
