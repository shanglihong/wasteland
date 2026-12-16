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
	apihottopic "github.com/shanglihong/wasteland/backend/src/api/hottopic"
	"github.com/shanglihong/wasteland/backend/src/api/middleware"
	apireading "github.com/shanglihong/wasteland/backend/src/api/reading"
	apiuser "github.com/shanglihong/wasteland/backend/src/api/user"
	appauth "github.com/shanglihong/wasteland/backend/src/application/auth"
	apphealth "github.com/shanglihong/wasteland/backend/src/application/health"
	apphottopic "github.com/shanglihong/wasteland/backend/src/application/hottopic"
	appreading "github.com/shanglihong/wasteland/backend/src/application/reading"
	appuser "github.com/shanglihong/wasteland/backend/src/application/user"
	"github.com/shanglihong/wasteland/backend/src/common/config"
	domainauth "github.com/shanglihong/wasteland/backend/src/domain/auth"
	domainhottopic "github.com/shanglihong/wasteland/backend/src/domain/hottopic"
	domainreading "github.com/shanglihong/wasteland/backend/src/domain/reading"
	domainuser "github.com/shanglihong/wasteland/backend/src/domain/user"
	drvhealth "github.com/shanglihong/wasteland/backend/src/health"
	infrafeishu "github.com/shanglihong/wasteland/backend/src/infrastructure/feishu"
	infrahottopic "github.com/shanglihong/wasteland/backend/src/infrastructure/hottopic"
	inframysql "github.com/shanglihong/wasteland/backend/src/infrastructure/mysql"
	infraredis "github.com/shanglihong/wasteland/backend/src/infrastructure/redis"
	infraweread "github.com/shanglihong/wasteland/backend/src/infrastructure/weread"
	"github.com/shanglihong/wasteland/backend/src/schedulers"
	schedhottopic "github.com/shanglihong/wasteland/backend/src/schedulers/hottopic"
	schedreading "github.com/shanglihong/wasteland/backend/src/schedulers/reading"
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

	wereadVerifier, err := infraweread.NewCredentialVerifier(cfg.User.WeRead, nil)
	if err != nil {
		return nil, fmt.Errorf("init weread credential verifier: %w", err)
	}

	userDomainService := domainuser.NewDomainService(userRepo, cfg.User.SecretKey)
	userService, err := appuser.NewService(userDomainService, logger, wereadVerifier)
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

	hotTopicStore, err := infraredis.NewHotTopicStore(redisClient, cfg.HotTopic.KeyPrefix)
	if err != nil {
		return nil, fmt.Errorf("init redis hot topic store: %w", err)
	}
	hotTopicFetchers := infrahottopic.NewDefaultFetchers(infrahottopic.NewHTTPClient(cfg.HotTopic.HTTPTimeout))
	hotTopicDomainService := domainhottopic.NewDomainService()
	hotTopicService, err := apphottopic.NewService(
		hotTopicDomainService,
		hotTopicStore,
		hotTopicFetchers,
		apphottopic.Options{
			FetchTimeout:        cfg.HotTopic.HTTPTimeout,
			MaxItemsPerCategory: cfg.HotTopic.MaxItemsPerCategory,
			SnapshotTTL:         cfg.HotTopic.SnapshotTTL,
			SourceCacheTTL:      cfg.HotTopic.SourceCacheTTL,
		},
		logger,
	)
	if err != nil {
		return nil, fmt.Errorf("init hot topic application service: %w", err)
	}
	hotTopicHandler, err := apihottopic.NewHandler(hotTopicService)
	if err != nil {
		return nil, fmt.Errorf("init hot topic http handler: %w", err)
	}

	hotTopicSchedulerHandler, err := schedhottopic.NewHandler(hotTopicService)
	if err != nil {
		return nil, fmt.Errorf("init hot topic scheduler handler: %w", err)
	}

	readingRankStore, err := infraredis.NewReadingRankStore(redisClient, cfg.Reading.Rank.KeyPrefix)
	if err != nil {
		return nil, fmt.Errorf("init redis reading rank store: %w", err)
	}
	readingRankFetchers := infraweread.NewDefaultRankFetchers(infraweread.NewHTTPClient(cfg.Reading.Rank.HTTPTimeout))
	readingRankDomainService := domainreading.NewRankDomainService()
	readingRankService, err := appreading.NewRankService(
		readingRankDomainService,
		readingRankStore,
		readingRankFetchers,
		appreading.RankOptions{
			FetchTimeout:        cfg.Reading.Rank.HTTPTimeout,
			MaxItemsPerCategory: cfg.Reading.Rank.MaxItemsPerCategory,
			SnapshotTTL:         cfg.Reading.Rank.SnapshotTTL,
			SourceCacheTTL:      cfg.Reading.Rank.SourceCacheTTL,
		},
		logger,
	)
	if err != nil {
		return nil, fmt.Errorf("init reading rank application service: %w", err)
	}
	readingHandler, err := apireading.NewHandler(readingRankService)
	if err != nil {
		return nil, fmt.Errorf("init reading http handler: %w", err)
	}
	readingSchedulerHandler, err := schedreading.NewHandler(readingRankService)
	if err != nil {
		return nil, fmt.Errorf("init reading scheduler handler: %w", err)
	}

	// 仅列出 /api 下免 Session 鉴权的公开业务接口；/schedulers 与 /health 按路径前缀自动隔离，无需加入白名单。
	apiPublicRoutes := []middleware.PublicRoute{
		{Method: http.MethodPost, Path: apiauth.LarkAuthorizePath},
		{Method: http.MethodGet, Path: apiauth.LarkCallbackPath},
		{Method: http.MethodPost, Path: apiauth.LogoutPath},
		{Method: http.MethodGet, Path: apihottopic.ListPath},
		{Method: http.MethodGet, Path: apireading.RanksPath},
	}

	// 按路径前缀统一挂载鉴权中间件：/api -> Session，/schedulers -> TokenAuth；
	// 后续新增各域处理器直接注册到此处即可，无需再单独配置中间件。
	router, err := api.NewRouter(
		cfg.App.Mode,
		[]gin.HandlerFunc{
			middleware.Recovery(logger),
			api.ForPathPrefix(api.PathPrefix, middleware.Session(authService, cookieCfg, apiPublicRoutes...)),
			api.ForPathPrefix(schedulers.PathPrefix, schedulers.TokenAuth(cfg.Scheduler.HTTPToken)),
		},
		healthHandler,
		authHandler,
		userHandler,
		hotTopicHandler,
		hotTopicSchedulerHandler,
		readingHandler,
		readingSchedulerHandler,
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
