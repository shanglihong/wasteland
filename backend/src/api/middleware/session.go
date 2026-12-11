package middleware

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/shanglihong/wasteland/backend/src/api"
	apiauth "github.com/shanglihong/wasteland/backend/src/api/auth"
	appauth "github.com/shanglihong/wasteland/backend/src/application/auth"
	"github.com/shanglihong/wasteland/backend/src/common/apperr"
	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
)

// Session 负责受保护业务接口的入站会话鉴权：
// 读取会话 Cookie 并调用应用层校验，失效脏 Cookie 自动清理并返回 401，校验通过后注入标准 Request Context。
func Session(service appauth.Service, cfg apiauth.CookieConfig) gin.HandlerFunc {
	validCfg := cfg.Validate() == nil

	return func(c *gin.Context) {
		if service == nil || !validCfg {
			api.WriteError(c, apperr.Internal("服务会话配置异常，请稍后重试", errors.New("session middleware is not properly configured")))
			c.Abort()
			return
		}

		sessionID := apiauth.ReadSessionCookie(c.Request, cfg.Name)
		session, err := service.VerifySession(c.Request.Context(), appauth.VerifySessionReq{
			SessionID: sessionID,
		})
		if err != nil {
			if sessionID != "" {
				if appErr, ok := apperr.As(err); ok && appErr.Code == apperr.CodeAuthUnauthorized {
					apiauth.ClearSessionCookie(c.Writer, cfg)
				}
			}
			api.WriteError(c, err)
			c.Abort()
			return
		}

		ctx := commonauth.WithSession(c.Request.Context(), commonauth.SessionContext{
			SessionID:   session.ID,
			UserID:      session.UserID,
			Provider:    session.Provider,
			DisplayName: session.DisplayName,
			AvatarURL:   session.AvatarURL,
			Email:       session.Email,
		})
		c.Request = c.Request.WithContext(ctx)

		c.Next()
	}
}
