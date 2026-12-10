package auth

import (
	"errors"
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/shanglihong/wasteland/backend/src/api"
	appauth "github.com/shanglihong/wasteland/backend/src/application/auth"
)

const (
	// LarkCallbackPath 飞书授权回调登录路径。
	LarkCallbackPath = "/api/auth/lark/callback"
	// LogoutPath 退出登录路径（幂等清会话与 Cookie）。
	LogoutPath = "/api/auth/logout"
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
		return nil, fmt.Errorf("invalid auth cookie config: %w", err)
	}
	return &Handler{
		service:   service,
		cookieCfg: cookieCfg,
	}, nil
}

// RegisterRoutes 注册认证公开路由（登录回调与幂等退出登录）。
func (h *Handler) RegisterRoutes(router gin.IRoutes) {
	if h == nil || h.service == nil || router == nil {
		return
	}
	router.POST(LarkCallbackPath, h.LarkCallback)
	router.POST(LogoutPath, h.Logout)
}

// LarkCallback 处理飞书授权回调登录，签发 HttpOnly 会话 Cookie 并返回最小用户视图。
func (h *Handler) LarkCallback(c *gin.Context) {
	req, err := api.DecodeJSON[appauth.FeishuCallbackReq](c)
	if err != nil {
		api.WriteError(c, err)
		return
	}

	resp, err := h.service.LoginWithFeishu(c.Request.Context(), req)
	if err != nil {
		api.WriteError(c, err)
		return
	}

	SetSessionCookie(c.Writer, h.cookieCfg, resp.SessionID, resp.MaxAge)
	api.WriteSuccess(c, resp)
}

// Logout 幂等销毁服务端会话并下发清 Cookie 头；即使当前未携带有效 Cookie 也返回 200 OK。
func (h *Handler) Logout(c *gin.Context) {
	sessionID := ReadSessionCookie(c.Request, h.cookieCfg.Name)
	if _, err := h.service.RevokeSession(c.Request.Context(), appauth.RevokeSessionReq{
		SessionID: sessionID,
	}); err != nil {
		api.WriteError(c, err)
		return
	}

	ClearSessionCookie(c.Writer, h.cookieCfg)
	api.WriteSuccess(c, nil)
}
