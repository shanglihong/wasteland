package auth

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"
	"github.com/shanglihong/wasteland/backend/src/api"
	appauth "github.com/shanglihong/wasteland/backend/src/application/auth"
	"github.com/shanglihong/wasteland/backend/src/common/apperr"
)

const (
	// LarkAuthorizePath 生成飞书扫码授权地址并签发状态 Cookie 路径。
	LarkAuthorizePath = "/api/auth/lark/authorize"
	// LarkCallbackPath 飞书授权回调登录路径（后端直收并 302 重定向回首页）。
	LarkCallbackPath = "/api/auth/lark/callback"
	// MePath 获取当前登录用户展示资料路径（受 Session 中间件保护）。
	MePath = "/api/auth/me"
	// LogoutPath 退出登录路径（幂等清会话与 Cookie）。
	LogoutPath = "/api/auth/logout"

	callbackSuccessRedirectPath = "/"
	callbackErrorQueryKey       = "auth_error"
)

var _ api.RouteRegistrar = (*Handler)(nil)

type protectedRegistrar struct {
	handler *Handler
}

func (r protectedRegistrar) RegisterRoutes(router gin.IRoutes) {
	if r.handler == nil || r.handler.service == nil || router == nil {
		return
	}
	meHandler := api.Handle(r.handler.service.GetCurrentUser)
	router.GET(MePath, func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		meHandler(c)
	})
}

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

// RegisterRoutes 注册认证公开路由（授权地址签发、飞书回调与幂等退出登录）。
func (h *Handler) RegisterRoutes(router gin.IRoutes) {
	if h == nil || h.service == nil || router == nil {
		return
	}
	router.POST(LarkAuthorizePath, h.LarkAuthorize)
	router.GET(LarkCallbackPath, h.LarkCallback)
	router.POST(LogoutPath, h.Logout)
}

// ProtectedRoutes 返回受 Session 中间件保护的认证路由注册器（如 GET /api/auth/me）。
func (h *Handler) ProtectedRoutes() api.RouteRegistrar {
	return protectedRegistrar{handler: h}
}

// LarkAuthorize 生成飞书扫码授权 URL 并下发短时 HttpOnly 状态 Cookie。
func (h *Handler) LarkAuthorize(c *gin.Context) {
	c.Header("Cache-Control", "no-store")

	resp, err := h.service.PrepareFeishuAuthorize(c.Request.Context(), appauth.FeishuAuthorizeReq{})
	if err != nil {
		api.WriteError(c, err)
		return
	}

	SetOAuthStateCookie(c.Writer, h.cookieCfg.Secure, resp.State, resp.MaxAge)
	api.WriteSuccess(c, resp)
}

// LarkCallback 直收飞书 302 授权回调：校验并清除状态 Cookie、换票签发会话 Cookie，最后 302 重定向回首页。
func (h *Handler) LarkCallback(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	expectedState := ReadOAuthStateCookie(c.Request)
	ClearOAuthStateCookie(c.Writer, h.cookieCfg.Secure)

	req := appauth.FeishuCallbackReq{
		Code:          c.Query("code"),
		State:         c.Query("state"),
		ExpectedState: expectedState,
		ProviderError: c.Query("error"),
	}

	resp, err := h.service.LoginWithFeishu(c.Request.Context(), req)
	if err != nil {
		errCode := resolveCallbackErrorCode(err)
		c.Redirect(http.StatusFound, callbackSuccessRedirectPath+"?"+callbackErrorQueryKey+"="+url.QueryEscape(errCode))
		return
	}

	SetSessionCookie(c.Writer, h.cookieCfg, resp.SessionID, resp.MaxAge)
	c.Redirect(http.StatusFound, callbackSuccessRedirectPath)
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

func resolveCallbackErrorCode(err error) string {
	if appErr, ok := apperr.As(err); ok {
		switch appErr.Code {
		case apperr.CodeAuthCancelled,
			apperr.CodeAuthStateInvalid,
			apperr.CodeAuthInvalidParams,
			apperr.CodeAuthInvalidCode,
			apperr.CodeAuthProviderError,
			apperr.CodeInternalError:
			return appErr.Code
		}
	}
	return apperr.CodeInternalError
}
