package middleware

import (
	"context"
	"errors"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/shanglihong/wasteland/backend/src/api"
	"github.com/shanglihong/wasteland/backend/src/common/apperr"
)

// WeReadBindingChecker 定义校验当前登录用户是否已绑定微信读书密钥的最小应用层接口，
// 由 application/user.Service 隐式实现，保持驱动层仅依赖应用层且低耦合。
type WeReadBindingChecker interface {
	EnsureWeReadBound(ctx context.Context) error
}

// RequireWeReadBinding 校验当前会话用户为活跃态且已绑定微信读书密钥；
// 命中 skipRoutes 白名单的路由直接放行，其余路由校验失败时输出标准协议错误并中止请求，绝不向 Context 注入明文 API Key。
func RequireWeReadBinding(checker WeReadBindingChecker, skipRoutes ...PublicRoute) gin.HandlerFunc {
	allowlist := make(map[PublicRoute]struct{}, len(skipRoutes))
	for _, route := range skipRoutes {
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

		if checker == nil {
			api.WriteError(c, apperr.Of(apperr.KindInternal, errors.New("weread binding middleware is not properly configured")))
			c.Abort()
			return
		}
		if err := checker.EnsureWeReadBound(c.Request.Context()); err != nil {
			api.WriteError(c, err)
			c.Abort()
			return
		}
		c.Next()
	}
}
