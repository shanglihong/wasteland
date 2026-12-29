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
	rankService     appreading.RankService
	progressService appreading.ProgressService
	shelfService    appreading.ShelfService
	mindmapService  appreading.MindmapService
}

// NewHandler 创建阅读域 HTTP 处理器。
func NewHandler(
	rankService appreading.RankService,
	progressService appreading.ProgressService,
	shelfService appreading.ShelfService,
	mindmapService appreading.MindmapService,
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
	return &Handler{
		rankService:     rankService,
		progressService: progressService,
		shelfService:    shelfService,
		mindmapService:  mindmapService,
	}, nil
}

// RegisterRoutes 注册阅读域全部业务路由（微信读书绑定校验由 /api/reading 前缀中间件统一控制）。
func (h *Handler) RegisterRoutes(router gin.IRoutes) {
	if h == nil || h.rankService == nil || h.progressService == nil || h.shelfService == nil || h.mindmapService == nil || router == nil {
		return
	}

	router.GET(RanksPath, api.Handle(h.rankService.GetRankSnapshot))

	router.GET(ProgressPath, api.Handle(h.progressService.GetProgressSnapshot))
	router.GET(WeReadBooksPath, h.handleSearchWeReadBooks)

	router.GET(ShelfBooksPath, h.handleListShelfBooks)
	router.POST(ShelfBooksPath, api.Handle(h.shelfService.AddBook))
	router.GET(ShelfBookByIDPath, h.handleGetBook)
	router.PATCH(ShelfBookStatusPath, h.handleUpdateBookStatus)
	router.PATCH(ShelfBookGoalPath, h.handleUpdateBookGoal)
	router.PUT(ShelfBookTagsPath, h.handleReplaceBookTags)
	router.DELETE(ShelfBookByIDPath, h.handleDeleteBook)

	router.POST(ShelfBookConceptsPath, h.handleCreateConcept)
	router.PATCH(ShelfBookConceptByIDPath, h.handleUpdateConcept)
	router.DELETE(ShelfBookConceptByIDPath, h.handleDeleteConcept)

	router.GET(ShelfBookMindmapPath, h.handleGetMindmap)
	router.PUT(ShelfBookMindmapPath, h.handleSaveMindmap)

	router.GET(ShelfTagsPath, api.Handle(h.shelfService.ListTags))
	router.POST(ShelfTagsPath, api.Handle(h.shelfService.CreateTag))
	router.PATCH(ShelfTagByIDPath, h.handleRenameTag)
	router.DELETE(ShelfTagByIDPath, h.handleDeleteTag)

	router.GET(ConnectorsPath, api.Handle(h.shelfService.GetConnectors))
	router.PUT(WeReadImportConnectorPath, api.Handle(h.shelfService.UpdateWeReadImportConnector))
}

func (h *Handler) handleSearchWeReadBooks(c *gin.Context) {
	var refresh bool
	if rawRefresh := strings.TrimSpace(c.Query("refresh")); rawRefresh != "" {
		parsed, err := strconv.ParseBool(rawRefresh)
		if err != nil {
			api.WriteError(c, apperr.Of(apperr.KindInvalidParams, err))
			return
		}
		refresh = parsed
	}
	resp, err := h.shelfService.SearchWeReadBooks(c.Request.Context(), appreading.SearchWeReadBooksRequest{
		Keyword: c.Query("keyword"),
		Refresh: refresh,
	})
	if err != nil {
		api.WriteError(c, err)
		return
	}
	api.WriteSuccess(c, resp)
}

func (h *Handler) handleListShelfBooks(c *gin.Context) {
	var tagIDs []string
	if rawTagIDs := strings.TrimSpace(c.Query("tagIds")); rawTagIDs != "" {
		for _, part := range strings.Split(rawTagIDs, ",") {
			if trimmed := strings.TrimSpace(part); trimmed != "" {
				tagIDs = append(tagIDs, trimmed)
			}
		}
	}
	resp, err := h.shelfService.ListBooks(c.Request.Context(), appreading.ListShelfBooksRequest{
		Status:  c.Query("status"),
		TagIDs:  tagIDs,
		Keyword: c.Query("keyword"),
	})
	if err != nil {
		api.WriteError(c, err)
		return
	}
	api.WriteSuccess(c, resp)
}

func (h *Handler) handleUpdateBookStatus(c *gin.Context) {
	req, err := api.DecodeJSON[appreading.UpdateShelfBookStatusRequest](c)
	if err != nil {
		api.WriteError(c, err)
		return
	}
	req.BookID = c.Param("bookId")
	resp, err := h.shelfService.UpdateBookStatus(c.Request.Context(), req)
	if err != nil {
		api.WriteError(c, err)
		return
	}
	api.WriteSuccess(c, resp)
}

func (h *Handler) handleReplaceBookTags(c *gin.Context) {
	req, err := api.DecodeJSON[appreading.ReplaceShelfBookTagsRequest](c)
	if err != nil {
		api.WriteError(c, err)
		return
	}
	req.BookID = c.Param("bookId")
	resp, err := h.shelfService.ReplaceBookTags(c.Request.Context(), req)
	if err != nil {
		api.WriteError(c, err)
		return
	}
	api.WriteSuccess(c, resp)
}

func (h *Handler) handleDeleteBook(c *gin.Context) {
	resp, err := h.shelfService.DeleteBook(c.Request.Context(), appreading.DeleteShelfBookRequest{
		BookID: c.Param("bookId"),
	})
	if err != nil {
		api.WriteError(c, err)
		return
	}
	api.WriteSuccess(c, resp)
}

func (h *Handler) handleGetBook(c *gin.Context) {
	resp, err := h.shelfService.GetBook(c.Request.Context(), appreading.GetShelfBookRequest{
		BookID: c.Param("bookId"),
	})
	if err != nil {
		api.WriteError(c, err)
		return
	}
	api.WriteSuccess(c, resp)
}

func (h *Handler) handleUpdateBookGoal(c *gin.Context) {
	req, err := api.DecodeJSON[appreading.UpdateShelfBookGoalRequest](c)
	if err != nil {
		api.WriteError(c, err)
		return
	}
	req.BookID = c.Param("bookId")
	resp, err := h.shelfService.UpdateBookGoal(c.Request.Context(), req)
	if err != nil {
		api.WriteError(c, err)
		return
	}
	api.WriteSuccess(c, resp)
}

func (h *Handler) handleCreateConcept(c *gin.Context) {
	req, err := api.DecodeJSON[appreading.CreateBookConceptRequest](c)
	if err != nil {
		api.WriteError(c, err)
		return
	}
	req.BookID = c.Param("bookId")
	resp, err := h.shelfService.CreateConcept(c.Request.Context(), req)
	if err != nil {
		api.WriteError(c, err)
		return
	}
	api.WriteSuccess(c, resp)
}

func (h *Handler) handleUpdateConcept(c *gin.Context) {
	req, err := api.DecodeJSON[appreading.UpdateBookConceptRequest](c)
	if err != nil {
		api.WriteError(c, err)
		return
	}
	req.BookID = c.Param("bookId")
	req.ConceptID = c.Param("conceptId")
	resp, err := h.shelfService.UpdateConcept(c.Request.Context(), req)
	if err != nil {
		api.WriteError(c, err)
		return
	}
	api.WriteSuccess(c, resp)
}

func (h *Handler) handleDeleteConcept(c *gin.Context) {
	resp, err := h.shelfService.DeleteConcept(c.Request.Context(), appreading.DeleteBookConceptRequest{
		BookID:    c.Param("bookId"),
		ConceptID: c.Param("conceptId"),
	})
	if err != nil {
		api.WriteError(c, err)
		return
	}
	api.WriteSuccess(c, resp)
}

func (h *Handler) handleRenameTag(c *gin.Context) {
	req, err := api.DecodeJSON[appreading.RenameShelfTagRequest](c)
	if err != nil {
		api.WriteError(c, err)
		return
	}
	req.TagID = c.Param("tagId")
	resp, err := h.shelfService.RenameTag(c.Request.Context(), req)
	if err != nil {
		api.WriteError(c, err)
		return
	}
	api.WriteSuccess(c, resp)
}

func (h *Handler) handleDeleteTag(c *gin.Context) {
	resp, err := h.shelfService.DeleteTag(c.Request.Context(), appreading.DeleteShelfTagRequest{
		TagID: c.Param("tagId"),
	})
	if err != nil {
		api.WriteError(c, err)
		return
	}
	api.WriteSuccess(c, resp)
}

func (h *Handler) handleGetMindmap(c *gin.Context) {
	resp, err := h.mindmapService.GetMindmap(c.Request.Context(), appreading.GetBookMindmapRequest{
		BookID: c.Param("bookId"),
	})
	if err != nil {
		api.WriteError(c, err)
		return
	}
	api.WriteSuccess(c, resp)
}

func (h *Handler) handleSaveMindmap(c *gin.Context) {
	req, err := api.DecodeJSONWithLimit[appreading.SaveBookMindmapRequest](c, maxMindmapBodyBytes)
	if err != nil {
		api.WriteError(c, err)
		return
	}
	req.BookID = c.Param("bookId")
	resp, err := h.mindmapService.SaveMindmap(c.Request.Context(), req)
	if err != nil {
		api.WriteError(c, err)
		return
	}
	api.WriteSuccess(c, resp)
}
