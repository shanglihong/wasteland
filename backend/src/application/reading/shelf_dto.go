package reading

// SearchWeReadBooksRequest 表示搜索个人微信读书书架书籍的请求参数。
type SearchWeReadBooksRequest struct {
	Keyword string `json:"-"`
	Refresh bool   `json:"-"`
}

// WeReadBookItemDTO 表示选书搜索结果中的单本微信读书书籍条目。
type WeReadBookItemDTO struct {
	SourceBookID  string `json:"sourceBookId"`
	Title         string `json:"title"`
	Author        string `json:"author"`
	Cover         string `json:"cover,omitempty"`
	Genre         string `json:"genre,omitempty"`
	Progress      int    `json:"progress"`
	FinishReading bool   `json:"finishReading"`
	LastReadAt    string `json:"lastReadAt,omitempty"`
	URL           string `json:"url"`
	InShelf       bool   `json:"inShelf"`
}

// SearchWeReadBooksResponse 表示 GET /api/reading/weread/books 的响应体。
type SearchWeReadBooksResponse struct {
	Items []WeReadBookItemDTO `json:"items"`
}

// ListShelfBooksRequest 表示查询书架书籍列表的请求参数。
type ListShelfBooksRequest struct {
	Status  string   `json:"-"`
	TagIDs  []string `json:"-"`
	Keyword string   `json:"-"`
}

// ShelfStatusCountsDTO 表示书架全局状态分布计数。
type ShelfStatusCountsDTO struct {
	All      int `json:"all"`
	Reading  int `json:"reading"`
	Finished int `json:"finished"`
}

// ShelfTagRefDTO 表示书籍卡片上关联的标签摘要。
type ShelfTagRefDTO struct {
	TagID string `json:"tagId"`
	Name  string `json:"name"`
}

// ShelfBookDTO 表示书架单本书籍的完整协议响应对象。
type ShelfBookDTO struct {
	BookID        string           `json:"bookId"`
	Source        string           `json:"source"`
	SourceBookID  string           `json:"sourceBookId"`
	Title         string           `json:"title"`
	Author        string           `json:"author"`
	Cover         string           `json:"cover,omitempty"`
	Genre         string           `json:"genre,omitempty"`
	URL           string           `json:"url"`
	ReadingGoal   string           `json:"readingGoal"`
	SourceStatus  string           `json:"sourceStatus"`
	ShelfStatus   string           `json:"shelfStatus"`
	Progress      int              `json:"progress"`
	LastReadAt    string           `json:"lastReadAt,omitempty"`
	Tags          []ShelfTagRefDTO `json:"tags"`
	FragmentCount int              `json:"fragmentCount"`
	CreatedAt     string           `json:"createdAt"`
	UpdatedAt     string           `json:"updatedAt"`
}

// ListShelfBooksResponse 表示 GET /api/reading/shelf/books 的响应体。
type ListShelfBooksResponse struct {
	Counts ShelfStatusCountsDTO `json:"counts"`
	Items  []ShelfBookDTO       `json:"items"`
}

// AddShelfBookRequest 表示 POST /api/reading/shelf/books 的请求体。
type AddShelfBookRequest struct {
	SourceBookID string `json:"sourceBookId"`
	ReadingGoal  string `json:"readingGoal"`
}

// UpdateShelfBookStatusRequest 表示 PATCH /api/reading/shelf/books/:bookId/status 的请求参数。
type UpdateShelfBookStatusRequest struct {
	BookID string `json:"-"`
	Status string `json:"status"`
}

// ReplaceShelfBookTagsRequest 表示 PUT /api/reading/shelf/books/:bookId/tags 的请求参数。
type ReplaceShelfBookTagsRequest struct {
	BookID string   `json:"-"`
	TagIDs []string `json:"tagIds"`
}

// DeleteShelfBookRequest 表示 DELETE /api/reading/shelf/books/:bookId 的请求参数。
type DeleteShelfBookRequest struct {
	BookID string `json:"-"`
}

// DeleteShelfBookResponse 表示删除书架书籍的响应体。
type DeleteShelfBookResponse struct {
	BookID string `json:"bookId"`
}

// GetShelfBookRequest 表示 GET /api/reading/shelf/books/:bookId 的请求参数。
type GetShelfBookRequest struct {
	BookID string `json:"-"`
}

// BookConceptDTO 表示书籍核心概念词条的完整协议响应对象。
type BookConceptDTO struct {
	ConceptID   string `json:"conceptId"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

// ShelfBookDetailDTO 表示 GET /api/reading/shelf/books/:bookId 的单书主页详情响应体。
type ShelfBookDetailDTO struct {
	ShelfBookDTO
	Concepts []BookConceptDTO `json:"concepts"`
}

// UpdateShelfBookGoalRequest 表示 PATCH /api/reading/shelf/books/:bookId/goal 的请求参数。
type UpdateShelfBookGoalRequest struct {
	BookID      string `json:"-"`
	ReadingGoal string `json:"readingGoal"`
}

// CreateBookConceptRequest 表示 POST /api/reading/shelf/books/:bookId/concepts 的请求参数。
type CreateBookConceptRequest struct {
	BookID      string `json:"-"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// UpdateBookConceptRequest 表示 PATCH /api/reading/shelf/books/:bookId/concepts/:conceptId 的请求参数。
type UpdateBookConceptRequest struct {
	BookID      string `json:"-"`
	ConceptID   string `json:"-"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// DeleteBookConceptRequest 表示 DELETE /api/reading/shelf/books/:bookId/concepts/:conceptId 的请求参数。
type DeleteBookConceptRequest struct {
	BookID    string `json:"-"`
	ConceptID string `json:"-"`
}

// DeleteBookConceptResponse 表示删除书籍核心概念的响应体。
type DeleteBookConceptResponse struct {
	ConceptID string `json:"conceptId"`
}

// ListShelfTagsRequest 表示 GET /api/reading/shelf/tags 的空请求。
type ListShelfTagsRequest struct{}

// ShelfTagDTO 表示书架自定义标签的完整协议响应对象。
type ShelfTagDTO struct {
	TagID     string `json:"tagId"`
	Name      string `json:"name"`
	BookCount int    `json:"bookCount"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

// ListShelfTagsResponse 表示 GET /api/reading/shelf/tags 的响应体。
type ListShelfTagsResponse struct {
	Items []ShelfTagDTO `json:"items"`
}

// CreateShelfTagRequest 表示 POST /api/reading/shelf/tags 的请求体。
type CreateShelfTagRequest struct {
	Name string `json:"name"`
}

// RenameShelfTagRequest 表示 PATCH /api/reading/shelf/tags/:tagId 的请求参数。
type RenameShelfTagRequest struct {
	TagID string `json:"-"`
	Name  string `json:"name"`
}

// DeleteShelfTagRequest 表示 DELETE /api/reading/shelf/tags/:tagId 的请求参数。
type DeleteShelfTagRequest struct {
	TagID string `json:"-"`
}

// DeleteShelfTagResponse 表示删除标签的响应体。
type DeleteShelfTagResponse struct {
	TagID string `json:"tagId"`
}

// GetReadingConnectorsRequest 表示 GET /api/reading/connectors 的空请求。
type GetReadingConnectorsRequest struct{}

// WeReadImportConnectorDTO 表示微信读书笔记导入连接器配置。
type WeReadImportConnectorDTO struct {
	Enabled   bool   `json:"enabled"`
	UpdatedAt string `json:"updatedAt,omitempty"`
}

// ReadingConnectorsResponse 表示阅读连接器配置响应体。
type ReadingConnectorsResponse struct {
	WeReadImport WeReadImportConnectorDTO `json:"wereadImport"`
}

// UpdateWeReadImportConnectorRequest 表示 PUT /api/reading/connectors/weread-import 的请求体。
type UpdateWeReadImportConnectorRequest struct {
	Enabled *bool `json:"enabled"`
}
