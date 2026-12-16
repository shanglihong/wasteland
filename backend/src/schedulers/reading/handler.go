package reading

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/shanglihong/wasteland/backend/src/api"
	appreading "github.com/shanglihong/wasteland/backend/src/application/reading"
)

const (
	// RefreshRanksPath 外部定时任务触发阅读榜单刷新的独立 HTTP 路径（与 /api/* 隔离）。
	RefreshRanksPath = "/schedulers/reading/ranks/refresh"
	// RefreshProgressPath 外部定时任务触发个人阅读进度刷新的独立 HTTP 路径（支持可选 ?user_id= 定向刷新）。
	RefreshProgressPath = "/schedulers/reading/progress/refresh"
)

var _ api.RouteRegistrar = (*Handler)(nil)

// Handler 提供阅读域定时任务 HTTP 触发入口，仅依赖应用层 reading.RankService 与 reading.ProgressService。
// 鉴权由 schedulers.TokenAuth 中间件统一接管。
type Handler struct {
	rankService     appreading.RankService
	progressService appreading.ProgressService
}

// NewHandler 创建阅读域定时任务 HTTP 处理器。
func NewHandler(rankService appreading.RankService, progressService appreading.ProgressService) (*Handler, error) {
	if rankService == nil {
		return nil, errors.New("reading rank application service must not be nil")
	}
	if progressService == nil {
		return nil, errors.New("reading progress application service must not be nil")
	}
	return &Handler{
		rankService:     rankService,
		progressService: progressService,
	}, nil
}

// RegisterRoutes 注册阅读域定时任务触发路由。
func (h *Handler) RegisterRoutes(router gin.IRoutes) {
	if h == nil || h.rankService == nil || h.progressService == nil || router == nil {
		return
	}
	router.POST(RefreshRanksPath, api.Handle(h.rankService.RefreshRankSnapshot))
	router.POST(RefreshProgressPath, h.handleRefreshProgress)
}

func (h *Handler) handleRefreshProgress(c *gin.Context) {
	resp, err := h.progressService.RefreshProgressSnapshots(c.Request.Context(), appreading.RefreshProgressRequest{
		UserID: c.Query("user_id"),
	})
	if err != nil {
		api.WriteError(c, err)
		return
	}
	api.WriteSuccess(c, resp)
}
