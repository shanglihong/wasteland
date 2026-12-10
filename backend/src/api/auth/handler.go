package auth

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/shanglihong/wasteland/backend/src/api"
	appauth "github.com/shanglihong/wasteland/backend/src/application/auth"
	"github.com/shanglihong/wasteland/backend/src/common/apperr"
)

const maxCallbackRequestBodyBytes = 64 << 10 // 64 KiB

var _ api.RouteRegistrar = (*Handler)(nil)

type larkCallbackRequest struct {
	Code        string `json:"code"`
	State       string `json:"state"`
	RedirectURI string `json:"redirectUri"`
}

type authUserVO struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Provider  string `json:"provider"`
	AvatarURL string `json:"avatarUrl,omitempty"`
	Email     string `json:"email,omitempty"`
}

type authUserResponse struct {
	User authUserVO `json:"user"`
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
	router.POST("/api/auth/lark/callback", h.LarkCallback)
	router.POST("/api/auth/logout", h.Logout)
}

// LarkCallback 处理飞书授权回调登录，签发 HttpOnly 会话 Cookie 并返回前端最小用户展示模型。
func (h *Handler) LarkCallback(c *gin.Context) {
	if h == nil || h.service == nil {
		api.WriteError(c, nil)
		return
	}

	req, err := decodeLarkCallbackRequest(c.Writer, c.Request)
	if err != nil {
		api.WriteError(c, err)
		return
	}

	result, err := h.service.LoginWithFeishu(c.Request.Context(), appauth.FeishuCallbackInput{
		Code:        req.Code,
		State:       req.State,
		RedirectURI: req.RedirectURI,
	})
	if err != nil {
		api.WriteError(c, err)
		return
	}

	SetSessionCookie(c.Writer, h.cookieCfg, result.SessionID, result.MaxAge)
	c.JSON(http.StatusOK, authUserResponse{User: toAuthUserVO(result.User)})
}

func toAuthUserVO(user appauth.AuthenticatedUser) authUserVO {
	return authUserVO{
		ID:        user.ID,
		Name:      user.Name,
		Provider:  string(user.Provider),
		AvatarURL: user.AvatarURL,
		Email:     user.Email,
	}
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

func decodeLarkCallbackRequest(w http.ResponseWriter, r *http.Request) (larkCallbackRequest, error) {
	if r == nil || r.Body == nil {
		return larkCallbackRequest{}, apperr.BadRequest(apperr.CodeAuthInvalidParams, "请求体不能为空", nil)
	}

	limitedBody := http.MaxBytesReader(w, r.Body, maxCallbackRequestBodyBytes)
	decoder := json.NewDecoder(limitedBody)

	var req larkCallbackRequest
	if err := decoder.Decode(&req); err != nil {
		return larkCallbackRequest{}, apperr.BadRequest(apperr.CodeAuthInvalidParams, "请求体 JSON 格式无效", err)
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return larkCallbackRequest{}, apperr.BadRequest(apperr.CodeAuthInvalidParams, "请求体 JSON 格式无效", err)
	}
	return req, nil
}
