package auth

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/shanglihong/wasteland/backend/src/api"
	appauth "github.com/shanglihong/wasteland/backend/src/application/auth"
)

var _ api.RouteRegistrar = (*Handler)(nil)

// Handler 提供认证相关 HTTP 驱动层入口，仅依赖应用层 auth.Service。
type Handler struct {
	service   appauth.Service
	cookieCfg CookieConfig
}

// NewHandler 创建认证 HTTP 处理器。
func NewHandler(service appauth.Service, cookieCfg CookieConfig) (*Handler, error) {
	if service == nil {
		return nil, errors.New("auth application service must not be nil")
	}
	if err := cookieCfg.Validate(); err != nil {
		return nil, err
	}
	return &Handler{
		service:   service,
		cookieCfg: cookieCfg,
	}, nil
}

// RegisterRoutes 向 Gin 路由器注册认证驱动路由。
func (h *Handler) RegisterRoutes(router gin.IRoutes) {
	if h == nil || router == nil {
		return
	}
	router.POST("/api/auth/logout", h.Logout)
}

// Logout 幂等销毁服务端会话并清除浏览器会话 Cookie。
func (h *Handler) Logout(c *gin.Context) {
	if h == nil || h.service == nil {
		api.WriteError(c, nil)
		return
	}

	sessionID := ReadSessionCookie(c.Request, h.cookieCfg.Name)
	if err := h.service.RevokeSession(c.Request.Context(), sessionID); err != nil {
		api.WriteError(c, err)
		return
	}

	ClearSessionCookie(c.Writer, h.cookieCfg)
	c.Status(http.StatusNoContent)
}
