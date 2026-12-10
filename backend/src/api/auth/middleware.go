package auth

import (
	"github.com/gin-gonic/gin"
	"github.com/shanglihong/wasteland/backend/src/api"
	appauth "github.com/shanglihong/wasteland/backend/src/application/auth"
	"github.com/shanglihong/wasteland/backend/src/utils"
)

const sessionContextKey = "wasteland.auth.session"

// SessionAuthMiddleware 校验请求中的会话 Cookie，校验通过后将认证会话写入 Gin 上下文供下游路由复用。
func SessionAuthMiddleware(service appauth.Service, cookieName string) gin.HandlerFunc {
	validCookieName := utils.IsValidCookieName(cookieName)
	return func(c *gin.Context) {
		if service == nil || !validCookieName {
			api.WriteError(c, nil)
			c.Abort()
			return
		}

		sessionID := ReadSessionCookie(c.Request, cookieName)
		session, err := service.VerifySession(c.Request.Context(), sessionID)
		if err != nil {
			api.WriteError(c, err)
			c.Abort()
			return
		}

		c.Set(sessionContextKey, session)
		c.Next()
	}
}

// SessionFromContext 从 Gin 上下文中提取已通过鉴权的会话信息。
func SessionFromContext(c *gin.Context) (appauth.Session, bool) {
	if c == nil {
		return appauth.Session{}, false
	}
	raw, exists := c.Get(sessionContextKey)
	if !exists {
		return appauth.Session{}, false
	}
	session, ok := raw.(appauth.Session)
	return session, ok
}
