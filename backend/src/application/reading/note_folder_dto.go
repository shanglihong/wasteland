package reading

// NoteFolderDTO 表示单书碎片目录对外响应对象。
type NoteFolderDTO struct {
	FolderID  string `json:"folderId"`
	Name      string `json:"name"`
	SortOrder uint32 `json:"sortOrder"`
	NoteCount int    `json:"noteCount"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

// ListNoteFoldersRequest 表示 GET /api/reading/shelf/books/:bookId/folders 请求参数。
type ListNoteFoldersRequest struct {
	BookID string `json:"-"`
}

// ListNoteFoldersResponse 表示查询单书碎片目录列表响应体。
type ListNoteFoldersResponse struct {
	Items []NoteFolderDTO `json:"items"`
}

// CreateNoteFolderRequest 表示 POST /api/reading/shelf/books/:bookId/folders 请求参数。
type CreateNoteFolderRequest struct {
	BookID string `json:"-"`
	Name   string `json:"name"`
}

// RenameNoteFolderRequest 表示 PATCH /api/reading/shelf/books/:bookId/folders/:folderId 请求参数。
type RenameNoteFolderRequest struct {
	BookID   string `json:"-"`
	FolderID string `json:"-"`
	Name     string `json:"name"`
}

// DeleteNoteFolderRequest 表示 DELETE /api/reading/shelf/books/:bookId/folders/:folderId 请求参数。
type DeleteNoteFolderRequest struct {
	BookID   string `json:"-"`
	FolderID string `json:"-"`
}

// DeleteNoteFolderResponse 表示删除碎片目录响应体。
type DeleteNoteFolderResponse struct {
	FolderID string `json:"folderId"`
}

// GetNoteFolderContentRequest 表示 GET /api/reading/shelf/books/:bookId/folders/:folderId 请求参数。
type GetNoteFolderContentRequest struct {
	BookID   string `json:"-"`
	FolderID string `json:"-"`
}

// NoteHeadingDTO 表示碎片目录内的一二级小节标题对外响应对象。
type NoteHeadingDTO struct {
	HeadingID string `json:"headingId"`
	Level     uint8  `json:"level"`
	ParentID  string `json:"parentId"`
	Title     string `json:"title"`
	SortOrder uint32 `json:"sortOrder"`
}

// NoteItemDTO 表示碎片笔记对外响应对象。
type NoteItemDTO struct {
	NoteID         string   `json:"noteId"`
	BookID         string   `json:"bookId"`
	FolderID       string   `json:"folderId"`
	HeadingID      string   `json:"headingId"`
	ConceptID      string   `json:"conceptId"`
	Type           string   `json:"type"`
	Content        string   `json:"content"`
	SourceQuote    string   `json:"sourceQuote"`
	Location       string   `json:"location"`
	Source         string   `json:"source"`
	SourceURL      string   `json:"sourceUrl"`
	MindmapNodeIDs []string `json:"mindmapNodeIds"`
	Starred        bool     `json:"starred"`
	Answer         string   `json:"answer"`
	Resolved       bool     `json:"resolved"`
	Done           bool     `json:"done"`
	EmotionMood    string   `json:"emotionMood"`
	SortOrder      uint32   `json:"sortOrder"`
	CreatedAt      string   `json:"createdAt"`
	UpdatedAt      string   `json:"updatedAt"`
}

// NoteFolderContentResponse 表示单个碎片目录主体内容响应体。
type NoteFolderContentResponse struct {
	Folder   NoteFolderDTO    `json:"folder"`
	Headings []NoteHeadingDTO `json:"headings"`
	Notes    []NoteItemDTO    `json:"notes"`
}

// CreateNoteHeadingRequest 表示 POST /api/reading/shelf/books/:bookId/folders/:folderId/headings 请求参数。
type CreateNoteHeadingRequest struct {
	BookID   string `json:"-"`
	FolderID string `json:"-"`
	Level    uint8  `json:"level"`
	ParentID string `json:"parentId"`
	Title    string `json:"title"`
}

// RenameNoteHeadingRequest 表示 PATCH /api/reading/shelf/books/:bookId/folders/:folderId/headings/:headingId 请求参数。
type RenameNoteHeadingRequest struct {
	BookID    string `json:"-"`
	FolderID  string `json:"-"`
	HeadingID string `json:"-"`
	Title     string `json:"title"`
}

// DeleteNoteHeadingRequest 表示 DELETE /api/reading/shelf/books/:bookId/folders/:folderId/headings/:headingId 请求参数。
type DeleteNoteHeadingRequest struct {
	BookID    string `json:"-"`
	FolderID  string `json:"-"`
	HeadingID string `json:"-"`
}

// DeleteNoteHeadingResponse 表示删除目录小节标题响应体。
type DeleteNoteHeadingResponse struct {
	HeadingID string `json:"headingId"`
}

// CreateNoteRequest 表示 POST /api/reading/shelf/books/:bookId/notes 请求参数。
type CreateNoteRequest struct {
	BookID      string `json:"-"`
	FolderID    string `json:"folderId"`
	HeadingID   string `json:"headingId"`
	ConceptID   string `json:"conceptId"`
	Type        string `json:"type"`
	Content     string `json:"content"`
	SourceQuote string `json:"sourceQuote"`
	Location    string `json:"location"`
	Answer      string `json:"answer"`
	EmotionMood string `json:"emotionMood"`
}

// UpdateNoteRequest 表示 PATCH /api/reading/shelf/books/:bookId/notes/:noteId 请求参数。
type UpdateNoteRequest struct {
	BookID      string  `json:"-"`
	NoteID      string  `json:"-"`
	FolderID    *string `json:"folderId"`
	HeadingID   *string `json:"headingId"`
	ConceptID   *string `json:"conceptId"`
	Type        *string `json:"type"`
	Content     *string `json:"content"`
	SourceQuote *string `json:"sourceQuote"`
	Location    *string `json:"location"`
	Starred     *bool   `json:"starred"`
	Answer      *string `json:"answer"`
	Resolved    *bool   `json:"resolved"`
	Done        *bool   `json:"done"`
	EmotionMood *string `json:"emotionMood"`
}

// DeleteNoteRequest 表示 DELETE /api/reading/shelf/books/:bookId/notes/:noteId 请求参数。
type DeleteNoteRequest struct {
	BookID string `json:"-"`
	NoteID string `json:"-"`
}

// DeleteNoteResponse 表示软删除碎片笔记响应体。
type DeleteNoteResponse struct {
	NoteID string `json:"noteId"`
}

// MoveNoteRequest 表示 PATCH /api/reading/shelf/books/:bookId/notes/:noteId/position 请求参数。
type MoveNoteRequest struct {
	BookID       string `json:"-"`
	NoteID       string `json:"-"`
	FolderID     string `json:"folderId"`
	HeadingID    string `json:"headingId"`
	TargetNoteID string `json:"targetNoteId"`
	Position     string `json:"position"`
}

// ListNotesRequest 表示 GET /api/reading/notes 通用碎片查询请求参数。
type ListNotesRequest struct {
	BookID        string   `json:"-"`
	FolderID      string   `json:"-"`
	Types         []string `json:"-"`
	Keyword       string   `json:"-"`
	MindmapNodeID string   `json:"-"`
	Starred       *bool    `json:"-"`
	Resolved      *bool    `json:"-"`
	Done          *bool    `json:"-"`
	Limit         int      `json:"-"`
	Offset        int      `json:"-"`
}

// ListNotesResponse 表示 GET /api/reading/notes 通用碎片查询响应体。
type ListNotesResponse struct {
	Total int           `json:"total"`
	Items []NoteItemDTO `json:"items"`
}

// NoteMindmapLinkRequest 表示 PUT/DELETE /api/reading/shelf/books/:bookId/notes/:noteId/mindmap-links/:nodeId 请求参数。
type NoteMindmapLinkRequest struct {
	BookID string `json:"-"`
	NoteID string `json:"-"`
	NodeID string `json:"-"`
}
