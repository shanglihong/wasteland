package container

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/shanglihong/wasteland/backend/src/api"
	apphealth "github.com/shanglihong/wasteland/backend/src/application/health"
	"github.com/shanglihong/wasteland/backend/src/common/config"
	drvhealth "github.com/shanglihong/wasteland/backend/src/health"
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

// New 初始化基础设施客户端并完成依赖装配；若中途失败则自动清理已创建的连接。
func New(ctx context.Context, cfg config.Config, logger *slog.Logger) (*Container, error) {
	mysqlClient, err := inframysql.NewClient(ctx, cfg.MySQL)
	if err != nil {
		return nil, fmt.Errorf("init mysql client: %w", err)
	}

	redisClient, err := infraredis.NewClient(ctx, cfg.Redis)
	if err != nil {
		_ = mysqlClient.Close()
		return nil, fmt.Errorf("init redis client: %w", err)
	}

	healthService := apphealth.NewService(
		cfg.App.HealthTimeout,
		logger,
		mysqlClient,
		redisClient,
	)
	healthHandler := drvhealth.NewHandler(healthService)

	router, err := api.NewRouter(cfg.App.Mode, healthHandler)
	if err != nil {
		_ = redisClient.Close()
		_ = mysqlClient.Close()
		return nil, fmt.Errorf("init http router: %w", err)
	}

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
