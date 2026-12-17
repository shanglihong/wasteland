package middleware

import (
	"errors"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/shanglihong/wasteland/backend/src/api"
	apiauth "github.com/shanglihong/wasteland/backend/src/api/auth"
	appauth "github.com/shanglihong/wasteland/backend/src/application/auth"
	"github.com/shanglihong/wasteland/backend/src/common/apperr"
	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
)

// PublicRoute 定义免鉴权公开路由白名单条目（按 HTTP Method + Gin 路由模板精确匹配）。
type PublicRoute struct {
	Method string
	Path   string
}

// Session 负责全局默认入站会话鉴权：
// 命中 publicRoutes 白名单的公开路由直接放行，其余所有路由强制校验会话 Cookie；
// 失效脏 Cookie 自动清理并返回 401，校验通过后注入标准 Request Context。
func Session(service appauth.Service, cfg apiauth.CookieConfig, publicRoutes ...PublicRoute) gin.HandlerFunc {
	validCfg := cfg.Validate() == nil
	allowlist := make(map[PublicRoute]struct{}, len(publicRoutes))
	for _, route := range publicRoutes {
		method := strings.ToUpper(strings.TrimSpace(route.Method))
		path := strings.TrimSpace(route.Path)
		if method != "" && path != "" {
			allowlist[PublicRoute{Method: method, Path: path}] = struct{}{}
		}
	}

	return func(c *gin.Context) {
		if len(allowlist) > 0 {
			routePath := c.FullPath()
			if routePath == "" && c.Request != nil && c.Request.URL != nil {
				routePath = c.Request.URL.Path
			}
			if _, ok := allowlist[PublicRoute{Method: c.Request.Method, Path: routePath}]; ok {
				c.Next()
				return
			}
		}

		if service == nil || !validCfg {
			api.WriteError(c, apperr.Of(apperr.KindSessionMiddlewareMisconfigured, errors.New("session middleware is not properly configured")))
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
