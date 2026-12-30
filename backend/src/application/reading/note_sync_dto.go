package reading

// SyncBookNotesRequest 表示手动触发单书外部笔记同步的请求 DTO。
type SyncBookNotesRequest struct {
	BookID string `json:"-"`
	Source string `json:"source"`
}

// SyncBookNotesResponse 表示单书外部笔记同步结果响应 DTO。
type SyncBookNotesResponse struct {
	BookID             string `json:"bookId"`
	Source             string `json:"source"`
	CreatedCount       int    `json:"createdCount"`
	SkippedCount       int    `json:"skippedCount"`
	FolderCreatedCount int    `json:"folderCreatedCount"`
	SyncedAt           string `json:"syncedAt"`
}

// ScheduledSyncNotesRequest 表示定时任务触发外部笔记同步的请求 DTO。
type ScheduledSyncNotesRequest struct {
	Source string `json:"-"`
	UserID string `json:"-"`
}

// ScheduledSyncNotesResponse 表示定时任务批量同步外部笔记的汇总响应 DTO。
type ScheduledSyncNotesResponse struct {
	UpdatedAt         string `json:"updatedAt"`
	TotalUsers        int    `json:"totalUsers"`
	SyncedUsers       int    `json:"syncedUsers"`
	SkippedUsers      int    `json:"skippedUsers"`
	KeyInvalidUsers   int    `json:"keyInvalidUsers"`
	FailedUsers       int    `json:"failedUsers"`
	TotalCreatedNotes int    `json:"totalCreatedNotes"`
}
