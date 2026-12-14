package reading

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/shanglihong/wasteland/backend/src/api"
	appreading "github.com/shanglihong/wasteland/backend/src/application/reading"
)

const (
	// RanksPath 获取阅读榜单当前快照路径（已加入公开路由白名单，无需登录态）。
	RanksPath = "/api/reading/ranks"
)

var _ api.RouteRegistrar = (*Handler)(nil)

// Handler 提供阅读域 HTTP 驱动层入口，仅依赖应用层 reading.RankService。
type Handler struct {
	rankService appreading.RankService
}

// NewHandler 创建阅读域 HTTP 处理器。
func NewHandler(rankService appreading.RankService) (*Handler, error) {
	if rankService == nil {
		return nil, errors.New("reading rank application service must not be nil")
	}
	return &Handler{rankService: rankService}, nil
}

// RegisterRoutes 注册阅读域全部业务路由。
func (h *Handler) RegisterRoutes(router gin.IRoutes) {
	if h == nil || h.rankService == nil || router == nil {
		return
	}
	router.GET(RanksPath, api.Handle(h.rankService.GetRankSnapshot))
}
