package user

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/shanglihong/wasteland/backend/src/api"
	appuser "github.com/shanglihong/wasteland/backend/src/application/user"
)

const (
	// MePath 获取当前登录用户主档资料路径（默认受全局 Session 中间件保护）。
	MePath = "/api/users/me"
)

var _ api.RouteRegistrar = (*Handler)(nil)

// Handler 提供用户域 HTTP 驱动层入口，仅依赖应用层 user.Service。
type Handler struct {
	service appuser.Service
}

// NewHandler 创建用户 HTTP 处理器。
func NewHandler(service appuser.Service) (*Handler, error) {
	if service == nil {
		return nil, errors.New("user application service must not be nil")
	}
	return &Handler{service: service}, nil
}

// RegisterRoutes 注册用户模块全部路由；均由全局 Session 中间件默认鉴权。
func (h *Handler) RegisterRoutes(router gin.IRoutes) {
	if h == nil || h.service == nil || router == nil {
		return
	}
	router.GET(MePath, api.Handle(h.service.GetCurrentUser))
}
