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
)

var _ api.RouteRegistrar = (*Handler)(nil)

// Handler 提供阅读榜单定时任务 HTTP 触发入口，仅依赖应用层 reading.RankService。
// 鉴权由 schedulers.TokenAuth 中间件统一接管。
type Handler struct {
	rankService appreading.RankService
}

// NewHandler 创建阅读榜单定时任务 HTTP 处理器。
func NewHandler(rankService appreading.RankService) (*Handler, error) {
	if rankService == nil {
		return nil, errors.New("reading rank application service must not be nil")
	}
	return &Handler{rankService: rankService}, nil
}

// RegisterRoutes 注册阅读榜单定时任务触发路由。
func (h *Handler) RegisterRoutes(router gin.IRoutes) {
	if h == nil || h.rankService == nil || router == nil {
		return
	}
	router.POST(RefreshRanksPath, api.Handle(h.rankService.RefreshRankSnapshot))
}
