package hottopic

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/shanglihong/wasteland/backend/src/api"
	apphottopic "github.com/shanglihong/wasteland/backend/src/application/hottopic"
)

const (
	// ListPath 获取热点榜单当前快照路径（已加入公开路由白名单，无需登录态）。
	ListPath = "/api/hot-topics"
)

var _ api.RouteRegistrar = (*Handler)(nil)

// Handler 提供热点榜单 HTTP 驱动层入口，仅依赖应用层 hottopic.Service。
type Handler struct {
	service apphottopic.Service
}

// NewHandler 创建热点榜单 HTTP 处理器。
func NewHandler(service apphottopic.Service) (*Handler, error) {
	if service == nil {
		return nil, errors.New("hot topic application service must not be nil")
	}
	return &Handler{service: service}, nil
}

// RegisterRoutes 注册热点榜单模块全部路由。
func (h *Handler) RegisterRoutes(router gin.IRoutes) {
	if h == nil || h.service == nil || router == nil {
		return
	}
	router.GET(ListPath, api.Handle(h.service.GetSnapshot))
}
