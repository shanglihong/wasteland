package container

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/shanglihong/wasteland/backend/src/api"
	apiauth "github.com/shanglihong/wasteland/backend/src/api/auth"
	"github.com/shanglihong/wasteland/backend/src/api/middleware"
	apiuser "github.com/shanglihong/wasteland/backend/src/api/user"
	appauth "github.com/shanglihong/wasteland/backend/src/application/auth"
	apphealth "github.com/shanglihong/wasteland/backend/src/application/health"
	appuser "github.com/shanglihong/wasteland/backend/src/application/user"
	"github.com/shanglihong/wasteland/backend/src/common/config"
	domainauth "github.com/shanglihong/wasteland/backend/src/domain/auth"
	domainuser "github.com/shanglihong/wasteland/backend/src/domain/user"
	drvhealth "github.com/shanglihong/wasteland/backend/src/health"
	infrafeishu "github.com/shanglihong/wasteland/backend/src/infrastructure/feishu"
	inframysql "github.com/shanglihong/wasteland/backend/src/infrastructure/mysql"
	infraredis "github.com/shanglihong/wasteland/backend/src/infrastructure/redis"
)

// Container 负责后端所有基础设施实例、应用服务与驱动层处理器的依赖装配与生命周期管理。
// 基础设施客户端保持私有，防止外部绕过应用层直接操作底层数据源。
type Container struct {
	mysqlClient *inframysql.Client
	redisClient *infraredis.Client
	httpHandler http.Handler
}

// New 初始化基础设施客户端并完成依赖装配；若中途失败或 panic 则通过 defer 自动清理已创建的连接。
func New(ctx context.Context, cfg config.Config, logger *slog.Logger) (*Container, error) {
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("validate config: %w", err)
	}

	var (
		mysqlClient *inframysql.Client
		redisClient *infraredis.Client
		ready       bool
	)
	defer func() {
		if ready {
			return
		}
		if redisClient != nil {
			_ = redisClient.Close()
		}
		if mysqlClient != nil {
			_ = mysqlClient.Close()
		}
	}()

	var err error
	mysqlClient, err = inframysql.NewClient(ctx, cfg.MySQL)
	if err != nil {
		return nil, fmt.Errorf("init mysql client: %w", err)
	}

	redisClient, err = infraredis.NewClient(ctx, cfg.Redis)
	if err != nil {
		return nil, fmt.Errorf("init redis client: %w", err)
	}

	sessionStore, err := infraredis.NewSessionStore(redisClient, cfg.Auth.SessionKeyPrefix)
	if err != nil {
		return nil, fmt.Errorf("init redis session store: %w", err)
	}

	userRepo, err := inframysql.NewUserRepository(mysqlClient)
	if err != nil {
		return nil, fmt.Errorf("init mysql user repository: %w", err)
	}

	userDomainService := domainuser.NewDomainService(userRepo, nil)
	userService, err := appuser.NewService(userDomainService, logger)
	if err != nil {
		return nil, fmt.Errorf("init user application service: %w", err)
	}
	userHandler, err := apiuser.NewHandler(userService)
	if err != nil {
		return nil, fmt.Errorf("init user http handler: %w", err)
	}

	feishuOAuthClient, err := infrafeishu.NewOAuthClient(cfg.Auth.Feishu, nil)
	if err != nil {
		return nil, fmt.Errorf("init feishu oauth client: %w", err)
	}

	authDomainService := domainauth.NewDomainService(sessionStore, nil)
	authService, err := appauth.NewService(
		authDomainService,
		userDomainService,
		logger,
		appauth.Options{
			SessionTTL:                cfg.Auth.SessionTTL,
			FeishuAppID:               cfg.Auth.Feishu.AppID,
			FeishuAuthorizeURL:        cfg.Auth.Feishu.AuthorizeURL,
			FeishuAllowedRedirectURIs: cfg.Auth.Feishu.AllowedRedirectURIs,
		},
		feishuOAuthClient,
	)
	if err != nil {
		return nil, fmt.Errorf("init auth application service: %w", err)
	}

	cookieCfg := apiauth.CookieConfig{
		Name:   cfg.Auth.CookieName,
		Secure: cfg.Auth.CookieSecure,
	}
	authHandler, err := apiauth.NewHandler(authService, cookieCfg)
	if err != nil {
		return nil, fmt.Errorf("init auth http handler: %w", err)
	}

	healthService := apphealth.NewService(
		cfg.App.HealthTimeout,
		logger,
		mysqlClient,
		redisClient,
	)
	healthHandler := drvhealth.NewHandler(healthService)

	publicRoutes := []middleware.PublicRoute{
		{Method: http.MethodGet, Path: drvhealth.LivePath},
		{Method: http.MethodGet, Path: drvhealth.ReadyPath},
		{Method: http.MethodPost, Path: apiauth.LarkAuthorizePath},
		{Method: http.MethodGet, Path: apiauth.LarkCallbackPath},
		{Method: http.MethodPost, Path: apiauth.LogoutPath},
	}

	router, err := api.NewRouter(
		cfg.App.Mode,
		[]gin.HandlerFunc{
			middleware.Recovery(logger),
			middleware.Session(authService, cookieCfg, publicRoutes...),
		},
		healthHandler,
		authHandler,
		userHandler,
	)
	if err != nil {
		return nil, fmt.Errorf("init http router: %w", err)
	}

	ready = true
	return &Container{
		mysqlClient: mysqlClient,
		redisClient: redisClient,
		httpHandler: router,
	}, nil
}

// HTTPHandler 返回已完成路由与中间件装配的 HTTP 处理器。
func (c *Container) HTTPHandler() http.Handler {
	if c == nil {
		return nil
	}
	return c.httpHandler
}

// Close 按初始化逆序释放所有底层基础设施连接池。
func (c *Container) Close() error {
	if c == nil {
		return nil
	}

	var errs []error
	if c.redisClient != nil {
		if err := c.redisClient.Close(); err != nil {
			errs = append(errs, fmt.Errorf("close redis client: %w", err))
		}
	}
	if c.mysqlClient != nil {
		if err := c.mysqlClient.Close(); err != nil {
			errs = append(errs, fmt.Errorf("close mysql client: %w", err))
		}
	}
	return errors.Join(errs...)
}
