package reading

import (
	"errors"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/shanglihong/wasteland/backend/src/api"
	appreading "github.com/shanglihong/wasteland/backend/src/application/reading"
	"github.com/shanglihong/wasteland/backend/src/common/apperr"
)

const (
	// PathPrefix 阅读域统一路由前缀（用于挂载前缀级中间件，除 RanksPath 外均需绑定微信读书）。
	PathPrefix = "/api/reading"
	// RanksPath 获取阅读榜单当前快照路径（已加入公开路由与微信读书绑定校验白名单）。
	RanksPath = "/api/reading/ranks"
	// ProgressPath 获取当前登录用户个人阅读进度路径。
	ProgressPath = "/api/reading/progress"
	// WeReadBooksPath 搜索当前用户微信读书个人书架路径。
	WeReadBooksPath = "/api/reading/weread/books"
	// ShelfBooksPath 书架书籍列表与入架路径。
	ShelfBooksPath = "/api/reading/shelf/books"
	// ShelfBookByIDPath 书架单本书籍详情与删除路径。
	ShelfBookByIDPath = "/api/reading/shelf/books/:bookId"
	// ShelfBookStatusPath 书架单本书籍状态切换路径。
	ShelfBookStatusPath = "/api/reading/shelf/books/:bookId/status"
	// ShelfBookGoalPath 书架单本书籍阅读目标更新路径。
	ShelfBookGoalPath = "/api/reading/shelf/books/:bookId/goal"
	// ShelfBookTagsPath 书架单本书籍标签全量覆盖路径。
	ShelfBookTagsPath = "/api/reading/shelf/books/:bookId/tags"
	// ShelfBookConceptsPath 书籍核心概念创建路径。
	ShelfBookConceptsPath = "/api/reading/shelf/books/:bookId/concepts"
	// ShelfBookConceptByIDPath 书籍核心概念编辑与删除路径。
	ShelfBookConceptByIDPath = "/api/reading/shelf/books/:bookId/concepts/:conceptId"
	// ShelfBookMindmapPath 书籍全局思维导图查询与保存路径。
	ShelfBookMindmapPath = "/api/reading/shelf/books/:bookId/mindmap"
	// ShelfBookNotesSyncPath 单本书籍外部笔记手动同步路径。
	ShelfBookNotesSyncPath = "/api/reading/shelf/books/:bookId/notes/sync"
	// ShelfBookFoldersPath 单本书籍碎片目录列表与新建路径。
	ShelfBookFoldersPath = "/api/reading/shelf/books/:bookId/folders"
	// ShelfBookFolderByIDPath 单本书籍碎片目录详情、重命名与删除路径。
	ShelfBookFolderByIDPath = "/api/reading/shelf/books/:bookId/folders/:folderId"
	// ShelfBookFolderHeadingsPath 碎片目录内小节标题新建路径。
	ShelfBookFolderHeadingsPath = "/api/reading/shelf/books/:bookId/folders/:folderId/headings"
	// ShelfBookFolderHeadingByIDPath 碎片目录内小节标题重命名与删除路径。
	ShelfBookFolderHeadingByIDPath = "/api/reading/shelf/books/:bookId/folders/:folderId/headings/:headingId"
	// NotesPath 阅读域通用碎片笔记查询与搜索路径。
	NotesPath = "/api/reading/notes"
	// ShelfBookNotesPath 单本书籍碎片笔记新建路径。
	ShelfBookNotesPath = "/api/reading/shelf/books/:bookId/notes"
	// ShelfBookNoteByIDPath 单本书籍碎片笔记编辑与软删除路径。
	ShelfBookNoteByIDPath = "/api/reading/shelf/books/:bookId/notes/:noteId"
	// ShelfBookNotePositionPath 单本书籍碎片笔记挪动位置与排序路径。
	ShelfBookNotePositionPath = "/api/reading/shelf/books/:bookId/notes/:noteId/position"
	// ShelfBookNoteMindmapLinkPath 单本书籍碎片笔记挂载/取消挂载思维导图节点路径。
	ShelfBookNoteMindmapLinkPath = "/api/reading/shelf/books/:bookId/notes/:noteId/mindmap-links/:nodeId"
	// ShelfTagsPath 书架自定义标签列表与创建路径。
	ShelfTagsPath = "/api/reading/shelf/tags"
	// ShelfTagByIDPath 书架自定义标签重命名与删除路径。
	ShelfTagByIDPath = "/api/reading/shelf/tags/:tagId"
	// ConnectorsPath 阅读连接器配置查询路径。
	ConnectorsPath = "/api/reading/connectors"
	// WeReadImportConnectorPath 微信读书笔记导入开关更新路径。
	WeReadImportConnectorPath = "/api/reading/connectors/weread-import"

	// maxMindmapBodyBytes 思维导图保存请求体上限（600 KiB，兼容 512KB 导图数据及外层包装字段）。
	maxMindmapBodyBytes int64 = 600 << 10
)

var _ api.RouteRegistrar = (*Handler)(nil)

// Handler 提供阅读域 HTTP 驱动层入口，仅依赖应用层服务。
type Handler struct {
	rankService       appreading.RankService
	progressService   appreading.ProgressService
	shelfService      appreading.ShelfService
	mindmapService    appreading.MindmapService
	noteSyncService   appreading.NoteSyncService
	noteFolderService appreading.NoteFolderService
	noteService       appreading.NoteService
}

// NewHandler 创建阅读域 HTTP 处理器。
func NewHandler(
	rankService appreading.RankService,
	progressService appreading.ProgressService,
	shelfService appreading.ShelfService,
	mindmapService appreading.MindmapService,
	noteSyncService appreading.NoteSyncService,
	noteFolderService appreading.NoteFolderService,
	noteService appreading.NoteService,
) (*Handler, error) {
	if rankService == nil {
		return nil, errors.New("reading rank application service must not be nil")
	}
	if progressService == nil {
		return nil, errors.New("reading progress application service must not be nil")
	}
	if shelfService == nil {
		return nil, errors.New("reading shelf application service must not be nil")
	}
	if mindmapService == nil {
		return nil, errors.New("reading mindmap application service must not be nil")
	}
	if noteSyncService == nil {
		return nil, errors.New("reading note sync application service must not be nil")
	}
	if noteFolderService == nil {
		return nil, errors.New("reading note folder application service must not be nil")
	}
	if noteService == nil {
		return nil, errors.New("reading note application service must not be nil")
	}
	return &Handler{
		rankService:       rankService,
		progressService:   progressService,
		shelfService:      shelfService,
		mindmapService:    mindmapService,
		noteSyncService:   noteSyncService,
		noteFolderService: noteFolderService,
		noteService:       noteService,
	}, nil
}

// RegisterRoutes 注册阅读域全部业务路由（微信读书绑定校验由 /api/reading 前缀中间件统一控制）。
func (h *Handler) RegisterRoutes(router gin.IRoutes) {
	if h == nil || h.rankService == nil || h.progressService == nil || h.shelfService == nil || h.mindmapService == nil || h.noteSyncService == nil || h.noteFolderService == nil || h.noteService == nil || router == nil {
		return
	}

	router.GET(RanksPath, api.Handle(h.rankService.GetRankSnapshot))

	router.GET(ProgressPath, api.Handle(h.progressService.GetProgressSnapshot))
	router.GET(WeReadBooksPath, api.HandleWith(h.shelfService.SearchWeReadBooks, bindSearchWeReadBooksQuery))

	router.GET(ShelfBooksPath, api.HandleWith(h.shelfService.ListBooks, bindListShelfBooksQuery))
	router.POST(ShelfBooksPath, api.Handle(h.shelfService.AddBook))
	router.GET(ShelfBookByIDPath, api.Handle(h.shelfService.GetBook, api.WithParam("bookId", "BookID")))
	router.PATCH(ShelfBookStatusPath, api.Handle(h.shelfService.UpdateBookStatus, api.WithParam("bookId", "BookID")))
	router.PATCH(ShelfBookGoalPath, api.Handle(h.shelfService.UpdateBookGoal, api.WithParam("bookId", "BookID")))
	router.PUT(ShelfBookTagsPath, api.Handle(h.shelfService.ReplaceBookTags, api.WithParam("bookId", "BookID")))
	router.DELETE(ShelfBookByIDPath, api.Handle(h.shelfService.DeleteBook, api.WithParam("bookId", "BookID")))

	router.POST(ShelfBookConceptsPath, api.Handle(h.shelfService.CreateConcept, api.WithParam("bookId", "BookID")))
	router.PATCH(ShelfBookConceptByIDPath, api.Handle(h.shelfService.UpdateConcept, api.WithParam("bookId", "BookID"), api.WithParam("conceptId", "ConceptID")))
	router.DELETE(ShelfBookConceptByIDPath, api.Handle(h.shelfService.DeleteConcept, api.WithParam("bookId", "BookID"), api.WithParam("conceptId", "ConceptID")))

	router.GET(ShelfBookMindmapPath, api.Handle(h.mindmapService.GetMindmap, api.WithParam("bookId", "BookID")))
	router.PUT(ShelfBookMindmapPath, api.Handle(h.mindmapService.SaveMindmap, api.WithParam("bookId", "BookID"), api.WithMaxBodyBytes(maxMindmapBodyBytes)))
	router.POST(ShelfBookNotesSyncPath, api.Handle(h.noteSyncService.SyncBookNotes, api.WithParam("bookId", "BookID"), api.WithOptionalJSON()))

	router.GET(ShelfBookFoldersPath, api.Handle(h.noteFolderService.ListFolders, api.WithParam("bookId", "BookID")))
	router.POST(ShelfBookFoldersPath, api.Handle(h.noteFolderService.CreateFolder, api.WithParam("bookId", "BookID")))
	router.GET(ShelfBookFolderByIDPath, api.Handle(h.noteFolderService.GetFolderContent, api.WithParam("bookId", "BookID"), api.WithParam("folderId", "FolderID")))
	router.PATCH(ShelfBookFolderByIDPath, api.Handle(h.noteFolderService.RenameFolder, api.WithParam("bookId", "BookID"), api.WithParam("folderId", "FolderID")))
	router.DELETE(ShelfBookFolderByIDPath, api.Handle(h.noteFolderService.DeleteFolder, api.WithParam("bookId", "BookID"), api.WithParam("folderId", "FolderID")))

	router.POST(ShelfBookFolderHeadingsPath, api.Handle(h.noteFolderService.CreateHeading, api.WithParam("bookId", "BookID"), api.WithParam("folderId", "FolderID")))
	router.PATCH(ShelfBookFolderHeadingByIDPath, api.Handle(h.noteFolderService.RenameHeading, api.WithParam("bookId", "BookID"), api.WithParam("folderId", "FolderID"), api.WithParam("headingId", "HeadingID")))
	router.DELETE(ShelfBookFolderHeadingByIDPath, api.Handle(h.noteFolderService.DeleteHeading, api.WithParam("bookId", "BookID"), api.WithParam("folderId", "FolderID"), api.WithParam("headingId", "HeadingID")))

	router.GET(NotesPath, api.HandleWith(h.noteService.ListNotes, bindListNotesQuery))
	router.POST(ShelfBookNotesPath, api.Handle(h.noteService.CreateNote, api.WithParam("bookId", "BookID")))
	router.PATCH(ShelfBookNoteByIDPath, api.Handle(h.noteService.UpdateNote, api.WithParam("bookId", "BookID"), api.WithParam("noteId", "NoteID")))
	router.DELETE(ShelfBookNoteByIDPath, api.Handle(h.noteService.DeleteNote, api.WithParam("bookId", "BookID"), api.WithParam("noteId", "NoteID")))
	router.PATCH(ShelfBookNotePositionPath, api.Handle(h.noteService.MoveNote, api.WithParam("bookId", "BookID"), api.WithParam("noteId", "NoteID")))
	router.PUT(ShelfBookNoteMindmapLinkPath, api.Handle(h.noteService.LinkMindmapNode, api.WithParam("bookId", "BookID"), api.WithParam("noteId", "NoteID"), api.WithParam("nodeId", "NodeID")))
	router.DELETE(ShelfBookNoteMindmapLinkPath, api.Handle(h.noteService.UnlinkMindmapNode, api.WithParam("bookId", "BookID"), api.WithParam("noteId", "NoteID"), api.WithParam("nodeId", "NodeID")))

	router.GET(ShelfTagsPath, api.Handle(h.shelfService.ListTags))
	router.POST(ShelfTagsPath, api.Handle(h.shelfService.CreateTag))
	router.PATCH(ShelfTagByIDPath, api.Handle(h.shelfService.RenameTag, api.WithParam("tagId", "TagID")))
	router.DELETE(ShelfTagByIDPath, api.Handle(h.shelfService.DeleteTag, api.WithParam("tagId", "TagID")))

	router.GET(ConnectorsPath, api.Handle(h.shelfService.GetConnectors))
	router.PUT(WeReadImportConnectorPath, api.Handle(h.shelfService.UpdateWeReadImportConnector))
}

func bindSearchWeReadBooksQuery(c *gin.Context, req *appreading.SearchWeReadBooksRequest) error {
	if rawRefresh := strings.TrimSpace(c.Query("refresh")); rawRefresh != "" {
		parsed, err := strconv.ParseBool(rawRefresh)
		if err != nil {
			return apperr.Of(apperr.KindInvalidParams, err)
		}
		req.Refresh = parsed
	}
	req.Keyword = c.Query("keyword")
	return nil
}

func bindListShelfBooksQuery(c *gin.Context, req *appreading.ListShelfBooksRequest) error {
	if rawTagIDs := strings.TrimSpace(c.Query("tagIds")); rawTagIDs != "" {
		for part := range strings.SplitSeq(rawTagIDs, ",") {
			if trimmed := strings.TrimSpace(part); trimmed != "" {
				req.TagIDs = append(req.TagIDs, trimmed)
			}
		}
	}
	req.Status = c.Query("status")
	req.Keyword = c.Query("keyword")
	return nil
}

func bindListNotesQuery(c *gin.Context, req *appreading.ListNotesRequest) error {
	req.BookID = c.Query("bookId")
	req.FolderID = c.Query("folderId")
	req.Keyword = c.Query("keyword")
	req.MindmapNodeID = c.Query("mindmapNodeId")
	if rawTypes := strings.TrimSpace(c.Query("types")); rawTypes != "" {
		for part := range strings.SplitSeq(rawTypes, ",") {
			if trimmed := strings.TrimSpace(part); trimmed != "" {
				req.Types = append(req.Types, trimmed)
			}
		}
	}
	var err error
	if req.Starred, err = parseOptionalBoolQuery(c, "starred"); err != nil {
		return err
	}
	if req.Resolved, err = parseOptionalBoolQuery(c, "resolved"); err != nil {
		return err
	}
	if req.Done, err = parseOptionalBoolQuery(c, "done"); err != nil {
		return err
	}
	if rawLimit := strings.TrimSpace(c.Query("limit")); rawLimit != "" {
		parsed, parseErr := strconv.Atoi(rawLimit)
		if parseErr != nil {
			return apperr.Of(apperr.KindInvalidParams, parseErr)
		}
		req.Limit = parsed
	}
	if rawOffset := strings.TrimSpace(c.Query("offset")); rawOffset != "" {
		parsed, parseErr := strconv.Atoi(rawOffset)
		if parseErr != nil {
			return apperr.Of(apperr.KindInvalidParams, parseErr)
		}
		req.Offset = parsed
	}
	return nil
}

func parseOptionalBoolQuery(c *gin.Context, key string) (*bool, error) {
	raw := strings.TrimSpace(c.Query(key))
	if raw == "" {
		return nil, nil
	}
	parsed, err := strconv.ParseBool(raw)
	if err != nil {
		return nil, apperr.Of(apperr.KindInvalidParams, err)
	}
	return &parsed, nil
}
