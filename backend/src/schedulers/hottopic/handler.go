package hottopic

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/shanglihong/wasteland/backend/src/api"
	apphottopic "github.com/shanglihong/wasteland/backend/src/application/hottopic"
)

const (
	// RefreshPath 外部定时任务触发热点榜单刷新的独立 HTTP 路径（与 /api/* 隔离）。
	RefreshPath = "/schedulers/hot-topics/refresh"
)

var _ api.RouteRegistrar = (*Handler)(nil)

// Handler 提供热点榜单定时任务 HTTP 触发入口，仅依赖应用层 hottopic.Service。
// 鉴权由 schedulers.TokenAuth 中间件统一接管。
type Handler struct {
	service apphottopic.Service
}

// NewHandler 创建热点定时任务 HTTP 处理器。
func NewHandler(service apphottopic.Service) (*Handler, error) {
	if service == nil {
		return nil, errors.New("hot topic application service must not be nil")
	}
	return &Handler{service: service}, nil
}

// RegisterRoutes 注册热点定时任务触发路由。
func (h *Handler) RegisterRoutes(router gin.IRoutes) {
	if h == nil || h.service == nil || router == nil {
		return
	}
	router.POST(RefreshPath, api.Handle(h.service.RefreshSnapshot))
}
