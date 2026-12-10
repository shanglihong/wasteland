package api

import (
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
)

// RouteRegistrar 定义各驱动层处理器向 Gin 路由注册的统一契约。
type RouteRegistrar interface {
	RegisterRoutes(router gin.IRoutes)
}

// NewRouter 创建并配置 Gin HTTP 路由引擎，禁用默认的信任全部代理配置并注册全局中间件与公开路由模块。
func NewRouter(mode string, middlewares []gin.HandlerFunc, registrars ...RouteRegistrar) (*gin.Engine, error) {
	normalizedMode := strings.ToLower(strings.TrimSpace(mode))
	switch normalizedMode {
	case gin.DebugMode, gin.ReleaseMode, gin.TestMode:
	default:
		return nil, fmt.Errorf("invalid gin mode %q: must be one of debug, release, test", mode)
	}

	gin.SetMode(normalizedMode)

	router := gin.New()
	if err := router.SetTrustedProxies(nil); err != nil {
		return nil, fmt.Errorf("set trusted proxies: %w", err)
	}

	router.Use(gin.Logger())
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

// RegisterProtectedRoutes 在统一鉴权中间件保护下注册业务路由，不影响已注册的公开路由与健康探针。
func RegisterProtectedRoutes(router *gin.Engine, authMiddleware gin.HandlerFunc, registrars ...RouteRegistrar) {
	if router == nil || len(registrars) == 0 {
		return
	}
	group := router.Group("")
	if authMiddleware != nil {
		group.Use(authMiddleware)
	}
	for _, registrar := range registrars {
		if registrar != nil {
			registrar.RegisterRoutes(group)
		}
	}
}
