package container

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shanglihong/wasteland/backend/src/api"
	apiauth "github.com/shanglihong/wasteland/backend/src/api/auth"
	apihottopic "github.com/shanglihong/wasteland/backend/src/api/hottopic"
	apilantransfer "github.com/shanglihong/wasteland/backend/src/api/lantransfer"
	"github.com/shanglihong/wasteland/backend/src/api/middleware"
	apireading "github.com/shanglihong/wasteland/backend/src/api/reading"
	apiuser "github.com/shanglihong/wasteland/backend/src/api/user"
	appauth "github.com/shanglihong/wasteland/backend/src/application/auth"
	apphealth "github.com/shanglihong/wasteland/backend/src/application/health"
	apphottopic "github.com/shanglihong/wasteland/backend/src/application/hottopic"
	applantransfer "github.com/shanglihong/wasteland/backend/src/application/lantransfer"
	appreading "github.com/shanglihong/wasteland/backend/src/application/reading"
	appuser "github.com/shanglihong/wasteland/backend/src/application/user"
	"github.com/shanglihong/wasteland/backend/src/common/config"
	consreading "github.com/shanglihong/wasteland/backend/src/consumers/reading"
	domainauth "github.com/shanglihong/wasteland/backend/src/domain/auth"
	domainhottopic "github.com/shanglihong/wasteland/backend/src/domain/hottopic"
	domainlantransfer "github.com/shanglihong/wasteland/backend/src/domain/lantransfer"
	domainreading "github.com/shanglihong/wasteland/backend/src/domain/reading"
	domainbook "github.com/shanglihong/wasteland/backend/src/domain/reading/book"
	domainnote "github.com/shanglihong/wasteland/backend/src/domain/reading/note"
	domainuser "github.com/shanglihong/wasteland/backend/src/domain/user"
	drvhealth "github.com/shanglihong/wasteland/backend/src/health"
	infraeventbus "github.com/shanglihong/wasteland/backend/src/infrastructure/eventbus"
	infrafeishu "github.com/shanglihong/wasteland/backend/src/infrastructure/feishu"
	infrahottopic "github.com/shanglihong/wasteland/backend/src/infrastructure/hottopic"
	infralantransfer "github.com/shanglihong/wasteland/backend/src/infrastructure/lantransfer"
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
	mysqlClient    *inframysql.Client
	redisClient    *infraredis.Client
	lanTransferHub *infralantransfer.MemoryHub
	httpHandler    http.Handler
}

type wirer struct {
	err error
}

func wire[T any](w *wirer, label string, fn func() (T, error)) T {
	var zero T
	if w.err != nil {
		return zero
	}
	val, err := fn()
	if err != nil {
		w.err = fmt.Errorf("init %s: %w", label, err)
		return zero
	}
	return val
}

// New 初始化基础设施客户端并完成依赖装配；若中途失败或 panic 则通过 defer 自动清理已创建的连接。
func New(ctx context.Context, cfg config.Config, logger *slog.Logger) (*Container, error) {
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("validate config: %w", err)
	}

	var (
		w              wirer
		mysqlClient    *inframysql.Client
		redisClient    *infraredis.Client
		lanTransferHub *infralantransfer.MemoryHub
		ready          bool
	)
	defer func() {
		if ready {
			return
		}
		if lanTransferHub != nil {
			lanTransferHub.Close()
		}
		if redisClient != nil {
			_ = redisClient.Close()
		}
		if mysqlClient != nil {
			_ = mysqlClient.Close()
		}
	}()

	// 1. 基础存储、事件总线与共享外部网关
	mysqlClient = wire(&w, "mysql client", func() (*inframysql.Client, error) { return inframysql.NewClient(ctx, cfg.MySQL) })
	redisClient = wire(&w, "redis client", func() (*infraredis.Client, error) { return infraredis.NewClient(ctx, cfg.Redis) })
	wereadGateway := wire(&w, "weread gateway client", func() (*infraweread.GatewayClient, error) { return infraweread.NewGatewayClient(cfg.WeRead, nil) })
	eventBus := infraeventbus.NewMemoryBus(logger)

	// 2. 用户域与认证域（通过事件总线发布凭据变更事件，与阅读域完全解耦）
	userRepo := wire(&w, "mysql user repository", func() (*inframysql.UserRepository, error) { return inframysql.NewUserRepository(mysqlClient) })
	wereadVerifier := wire(&w, "weread credential verifier", func() (*infraweread.CredentialVerifier, error) {
		return infraweread.NewCredentialVerifierWithGateway(wereadGateway)
	})
	userDomain := domainuser.NewDomainService(userRepo, cfg.User.SecretKey)
	userService := wire(&w, "user application service", func() (appuser.Service, error) {
		return appuser.NewServiceWithPublisher(userDomain, eventBus, logger, wereadVerifier)
	})
	userHandler := wire(&w, "user http handler", func() (*apiuser.Handler, error) { return apiuser.NewHandler(userService) })

	sessionStore := wire(&w, "redis session store", func() (*infraredis.SessionStore, error) {
		return infraredis.NewSessionStore(redisClient, cfg.Auth.SessionKeyPrefix)
	})
	feishuClient := wire(&w, "feishu oauth client", func() (*infrafeishu.OAuthClient, error) { return infrafeishu.NewOAuthClient(cfg.Auth.Feishu, nil) })
	authService := wire(&w, "auth application service", func() (appauth.Service, error) {
		return appauth.NewService(domainauth.NewDomainService(sessionStore, nil), userDomain, logger, appauth.Options{
			SessionTTL:                cfg.Auth.SessionTTL,
			FeishuAppID:               cfg.Auth.Feishu.AppID,
			FeishuAuthorizeURL:        cfg.Auth.Feishu.AuthorizeURL,
			FeishuAllowedRedirectURIs: cfg.Auth.Feishu.AllowedRedirectURIs,
		}, feishuClient)
	})
	cookieCfg := apiauth.CookieConfig{Name: cfg.Auth.CookieName, Secure: cfg.Auth.CookieSecure}
	authHandler := wire(&w, "auth http handler", func() (*apiauth.Handler, error) { return apiauth.NewHandler(authService, cookieCfg) })

	// 3. 健康检查
	healthHandler := drvhealth.NewHandler(apphealth.NewService(cfg.App.HealthTimeout, logger, mysqlClient, redisClient))

	// 4. 热点榜单域
	hotTopicStore := wire(&w, "redis hot topic store", func() (*infraredis.HotTopicStore, error) {
		return infraredis.NewHotTopicStore(redisClient, cfg.HotTopic.KeyPrefix)
	})
	hotTopicService := wire(&w, "hot topic application service", func() (apphottopic.Service, error) {
		return apphottopic.NewService(
			domainhottopic.NewDomainService(hotTopicStore),
			infrahottopic.NewDefaultFetchers(infrahottopic.NewHTTPClient(cfg.HotTopic.HTTPTimeout)),
			apphottopic.Options{
				FetchTimeout:        cfg.HotTopic.HTTPTimeout,
				MaxItemsPerCategory: cfg.HotTopic.MaxItemsPerCategory,
				SnapshotTTL:         cfg.HotTopic.SnapshotTTL,
				SourceCacheTTL:      cfg.HotTopic.SourceCacheTTL,
			},
			logger,
		)
	})
	hotTopicHandler := wire(&w, "hot topic http handler", func() (*apihottopic.Handler, error) { return apihottopic.NewHandler(hotTopicService) })
	hotTopicScheduler := wire(&w, "hot topic scheduler handler", func() (*schedhottopic.Handler, error) { return schedhottopic.NewHandler(hotTopicService) })

	// 5. 阅读域（榜单 + 书架 + 个人进度 + 事件订阅）
	rankStore := wire(&w, "redis reading rank store", func() (*infraredis.ReadingRankStore, error) {
		return infraredis.NewReadingRankStore(redisClient, cfg.Reading.Rank.KeyPrefix)
	})
	rankService := wire(&w, "reading rank application service", func() (appreading.RankService, error) {
		return appreading.NewRankService(
			domainreading.NewRankDomainService(rankStore),
			infraweread.NewDefaultRankFetchers(infraweread.NewHTTPClient(cfg.Reading.Rank.HTTPTimeout)),
			appreading.RankOptions{
				FetchTimeout:        cfg.Reading.Rank.HTTPTimeout,
				MaxItemsPerCategory: cfg.Reading.Rank.MaxItemsPerCategory,
				SnapshotTTL:         cfg.Reading.Rank.SnapshotTTL,
				SourceCacheTTL:      cfg.Reading.Rank.SourceCacheTTL,
			},
			logger,
		)
	})
	progressFetcher := wire(&w, "weread reading progress fetcher", func() (*infraweread.ProgressFetcher, error) {
		return infraweread.NewProgressFetcher(wereadGateway)
	})
	wereadShelfCache := wire(&w, "redis weread shelf cache", func() (*infraredis.ReadingWeReadShelfCache, error) {
		return infraredis.NewReadingWeReadShelfCache(redisClient, cfg.Reading.Shelf.WeReadCacheKeyPrefix)
	})
	wereadShelfReader := wire(&w, "cached weread shelf reader", func() (*infraredis.CachedWeReadShelfReader, error) {
		return infraredis.NewCachedWeReadShelfReader(progressFetcher, wereadShelfCache, cfg.Reading.Shelf.WeReadCacheTTL, logger)
	})
	shelfRepo := wire(&w, "mysql reading shelf repository", func() (*inframysql.ReadingShelfRepository, error) {
		return inframysql.NewReadingShelfRepository(mysqlClient)
	})
	shelfDomain := domainbook.NewShelfDomainService(shelfRepo, wereadShelfReader, cfg.Reading.Shelf.MaxReadingBooks, cfg.Reading.Shelf.MaxTags, cfg.Reading.Shelf.MaxConceptsPerBook)
	progressService := wire(&w, "reading progress application service", func() (appreading.ProgressService, error) {
		return appreading.NewProgressService(
			userDomain,
			shelfDomain,
			progressFetcher,
			appreading.ProgressOptions{
				MaxItems:        cfg.Reading.Progress.MaxItems,
				BookConcurrency: cfg.Reading.Progress.BookConcurrency,
				UserConcurrency: cfg.Reading.Progress.UserConcurrency,
			},
			logger,
		)
	})
	shelfService := wire(&w, "reading shelf application service", func() (appreading.ShelfService, error) {
		return appreading.NewShelfService(
			userDomain,
			shelfDomain,
			progressFetcher,
			logger,
		)
	})
	mindmapRepo := wire(&w, "mysql reading mindmap repository", func() (*inframysql.ReadingMindmapRepository, error) {
		return inframysql.NewReadingMindmapRepository(mysqlClient)
	})
	mindmapDomain := domainnote.NewMindmapDomainService(mindmapRepo)
	mindmapService := wire(&w, "reading mindmap application service", func() (appreading.MindmapService, error) {
		return appreading.NewMindmapService(shelfDomain, mindmapDomain, logger)
	})
	wereadChapterCache := wire(&w, "redis weread chapter cache", func() (*infraredis.ReadingWeReadChapterCache, error) {
		return infraredis.NewReadingWeReadChapterCache(redisClient, cfg.Reading.NoteSync.WeReadChapterCacheKeyPrefix)
	})
	noteFetcher := wire(&w, "weread reading note fetcher", func() (*infraweread.NoteFetcher, error) {
		return infraweread.NewNoteFetcherWithChapterCache(wereadGateway, wereadChapterCache, cfg.Reading.NoteSync.WeReadChapterCacheTTL, logger)
	})
	noteSyncRepo := wire(&w, "mysql reading note sync repository", func() (*inframysql.ReadingNoteSyncRepository, error) {
		return inframysql.NewReadingNoteSyncRepository(mysqlClient)
	})
	noteSyncDomain := domainnote.NewNoteSyncDomainService(noteSyncRepo)
	noteSyncService := wire(&w, "reading note sync application service", func() (appreading.NoteSyncService, error) {
		return appreading.NewNoteSyncService(
			userDomain,
			shelfDomain,
			noteSyncDomain,
			appreading.NoteSyncOptions{
				UserConcurrency: cfg.Reading.NoteSync.UserConcurrency,
				BookConcurrency: cfg.Reading.NoteSync.BookConcurrency,
				PerUserTimeout:  cfg.Reading.NoteSync.PerUserTimeout,
			},
			logger,
			noteFetcher,
		)
	})
	noteFolderRepo := wire(&w, "mysql reading note folder repository", func() (*inframysql.ReadingNoteFolderRepository, error) {
		return inframysql.NewReadingNoteFolderRepository(mysqlClient)
	})
	noteFolderDomain := domainnote.NewNoteFolderDomainService(noteFolderRepo)
	noteFolderService := wire(&w, "reading note folder application service", func() (appreading.NoteFolderService, error) {
		return appreading.NewNoteFolderService(shelfDomain, noteFolderDomain, logger)
	})
	noteRepo := wire(&w, "mysql reading note repository", func() (*inframysql.ReadingNoteRepository, error) {
		return inframysql.NewReadingNoteRepository(mysqlClient)
	})
	noteDomain := domainnote.NewNoteDomainService(noteRepo)
	noteService := wire(&w, "reading note application service", func() (appreading.NoteService, error) {
		return appreading.NewNoteService(shelfDomain, noteDomain, logger)
	})
	readingConsumer := wire(&w, "reading weread credential consumer", func() (*consreading.WeReadCredentialChangedConsumer, error) {
		return consreading.NewWeReadCredentialChangedConsumer(shelfService)
	})
	if readingConsumer != nil {
		readingConsumer.Register(eventBus)
	}
	readingHandler := wire(&w, "reading http handler", func() (*apireading.Handler, error) {
		return apireading.NewHandler(rankService, progressService, shelfService, mindmapService, noteSyncService, noteFolderService, noteService)
	})
	readingScheduler := wire(&w, "reading scheduler handler", func() (*schedreading.Handler, error) {
		return schedreading.NewHandler(rankService, progressService, noteSyncService)
	})

	// 6. 局域网互传域（纯内存房间 + WebSocket 信令 + 定时不活跃回收）
	lanTransferHub = infralantransfer.NewMemoryHub()
	lanTransferDomain := wire(&w, "lan transfer domain service", func() (domainlantransfer.DomainService, error) {
		return domainlantransfer.NewDomainService(lanTransferHub, nil)
	})
	lanTransferService := wire(&w, "lan transfer application service", func() (applantransfer.Service, error) {
		return applantransfer.NewService(lanTransferDomain, logger)
	})
	if lanTransferService != nil {
		lanTransferHub.StartSweeper(time.Minute, func(now time.Time) {
			lanTransferService.SweepInactive(now)
		})
	}
	lanTransferHandler := wire(&w, "lan transfer http handler", func() (*apilantransfer.Handler, error) {
		return apilantransfer.NewHandler(lanTransferService, authService, cfg.Auth.CookieName, cfg.App.Mode, logger)
	})

	// 7. 路由与按前缀隔离的全局中间件
	apiPublicRoutes := []middleware.PublicRoute{
		{Method: http.MethodPost, Path: apiauth.LarkAuthorizePath},
		{Method: http.MethodGet, Path: apiauth.LarkCallbackPath},
		{Method: http.MethodPost, Path: apiauth.LogoutPath},
		{Method: http.MethodGet, Path: apihottopic.ListPath},
		{Method: http.MethodGet, Path: apireading.RanksPath},
		{Method: http.MethodGet, Path: apilantransfer.WSPath},
	}
	readingWeReadSkipRoutes := []middleware.PublicRoute{
		{Method: http.MethodGet, Path: apireading.RanksPath},
	}
	router := wire(&w, "http router", func() (*gin.Engine, error) {
		return api.NewRouterWithTrustedProxies(
			cfg.App.Mode,
			cfg.App.TrustedProxies,
			[]gin.HandlerFunc{
				middleware.Recovery(logger),
				middleware.AccessLog(logger),
				api.ForPathPrefix(api.PathPrefix, middleware.Session(authService, cookieCfg, apiPublicRoutes...)),
				api.ForPathPrefix(apireading.PathPrefix, middleware.RequireWeReadBinding(userService, readingWeReadSkipRoutes...)),
				api.ForPathPrefix(schedulers.PathPrefix, schedulers.TokenAuth(cfg.Scheduler.HTTPToken)),
			},
			healthHandler, authHandler, userHandler,
			hotTopicHandler, hotTopicScheduler,
			readingHandler, readingScheduler,
			lanTransferHandler,
		)
	})
	if w.err != nil {
		return nil, w.err
	}

	ready = true
	return &Container{
		mysqlClient:    mysqlClient,
		redisClient:    redisClient,
		lanTransferHub: lanTransferHub,
		httpHandler:    router,
	}, nil
}

// HTTPHandler 返回已完成路由与中间件装配的 HTTP 处理器。
func (c *Container) HTTPHandler() http.Handler {
	if c == nil {
		return nil
	}
	return c.httpHandler
}

// Close 按初始化逆序释放所有底层基础设施连接池与内存信令中心。
func (c *Container) Close() error {
	if c == nil {
		return nil
	}
	if c.lanTransferHub != nil {
		c.lanTransferHub.Close()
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
