package api

import (
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	// PathPrefix 面向前端业务 API 的统一路由前缀。
	PathPrefix = "/api"
)

// RouteRegistrar 定义各驱动层处理器向 Gin 路由注册的统一契约。
type RouteRegistrar interface {
	RegisterRoutes(router gin.IRoutes)
}

// ForPathPrefix 将中间件限定为仅对指定路径段前缀生效（例如 "/api" 匹配 "/api" 及 "/api/..."，不误匹配 "/apiary"）。
// 挂载至根路由后，新增对应前缀下的处理器时无需再关心中间件分组。
func ForPathPrefix(prefix string, mw gin.HandlerFunc) gin.HandlerFunc {
	normalized := strings.TrimSpace(prefix)
	if normalized != "/" {
		normalized = strings.TrimRight(normalized, "/")
	}
	if normalized == "" || mw == nil {
		return func(c *gin.Context) {
			c.Next()
		}
	}
	return func(c *gin.Context) {
		path := c.FullPath()
		if path == "" && c.Request != nil && c.Request.URL != nil {
			path = c.Request.URL.Path
		}
		if matchPathPrefix(path, normalized) {
			mw(c)
			return
		}
		c.Next()
	}
}

func matchPathPrefix(path, prefix string) bool {
	if prefix == "/" {
		return strings.HasPrefix(path, "/")
	}
	return path == prefix || strings.HasPrefix(path, prefix+"/")
}

// NewRouter 创建并配置 Gin HTTP 路由引擎，禁用默认的信任全部代理配置并注册全局中间件与业务路由模块。
func NewRouter(mode string, middlewares []gin.HandlerFunc, registrars ...RouteRegistrar) (*gin.Engine, error) {
	return NewRouterWithTrustedProxies(mode, nil, middlewares, registrars...)
}

// NewRouterWithTrustedProxies 创建并配置 Gin HTTP 路由引擎，按显式列表配置可信反向代理（为空时不信任任何代理头）。
func NewRouterWithTrustedProxies(mode string, trustedProxies []string, middlewares []gin.HandlerFunc, registrars ...RouteRegistrar) (*gin.Engine, error) {
	normalizedMode := strings.ToLower(strings.TrimSpace(mode))
	switch normalizedMode {
	case gin.DebugMode, gin.ReleaseMode, gin.TestMode:
	default:
		return nil, fmt.Errorf("invalid gin mode %q: must be one of debug, release, test", mode)
	}

	router := gin.New()
	if len(trustedProxies) == 0 {
		if err := router.SetTrustedProxies(nil); err != nil {
			return nil, fmt.Errorf("set trusted proxies: %w", err)
		}
	} else {
		if err := router.SetTrustedProxies(trustedProxies); err != nil {
			return nil, fmt.Errorf("set trusted proxies: %w", err)
		}
	}

	for _, mw := range middlewares {
		if mw != nil {
			router.Use(mw)
		}
	}

	for _, registrar := range registrars {
		if registrar != nil {
			registrar.RegisterRoutes(router)
		}
	}

	return router, nil
}
