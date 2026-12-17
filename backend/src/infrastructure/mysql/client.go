package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	mysqldriver "github.com/go-sql-driver/mysql"
	"github.com/shanglihong/wasteland/backend/src/common/config"
	commonhealth "github.com/shanglihong/wasteland/backend/src/common/health"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

var _ commonhealth.DependencyChecker = (*Client)(nil)

// Client 封装基于 GORM 的并发安全 MySQL 连接池客户端。
type Client struct {
	db    *gorm.DB
	sqlDB *sql.DB
}

// BuildDSN 使用驱动标准配置构造安全转义的 MySQL DSN。
func BuildDSN(cfg config.MySQLConfig) string {
	driverCfg := mysqldriver.NewConfig()
	driverCfg.User = cfg.User
	driverCfg.Passwd = cfg.Password
	driverCfg.Net = "tcp"
	driverCfg.Addr = net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port))
	driverCfg.DBName = cfg.Database
	driverCfg.Timeout = cfg.ConnectTimeout
	driverCfg.ReadTimeout = cfg.ReadTimeout
	driverCfg.WriteTimeout = cfg.WriteTimeout
	driverCfg.ParseTime = true
	driverCfg.Loc = time.UTC
	driverCfg.Collation = "utf8mb4_unicode_ci"
	return driverCfg.FormatDSN()
}

// NewClient 初始化 MySQL 连接池并执行启动期连通性校验。
func NewClient(ctx context.Context, cfg config.MySQLConfig) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("validate mysql config: %w", err)
	}

	logLevel, err := parseLogLevel(cfg.LogLevel)
	if err != nil {
		return nil, err
	}

	db, err := gorm.Open(gormmysql.Open(BuildDSN(cfg)), &gorm.Config{
		Logger:  gormlogger.Default.LogMode(logLevel),
		NowFunc: func() time.Time { return time.Now().UTC() },
	})
	if err != nil {
		return nil, fmt.Errorf("open mysql connection: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("extract underlying sql.DB: %w", err)
	}

	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	sqlDB.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)

	pingCtx, cancel := context.WithTimeout(ctx, cfg.ConnectTimeout)
	defer cancel()

	if err := sqlDB.PingContext(pingCtx); err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("ping mysql: %w", err)
	}

	return &Client{
		db:    db,
		sqlDB: sqlDB,
	}, nil
}

// Name 返回健康探针依赖名称。
func (c *Client) Name() string {
	return "mysql"
}

// DB 返回底层的 *gorm.DB 实例（并发安全）。
func (c *Client) DB() *gorm.DB {
	if c == nil {
		return nil
	}
	return c.db
}

// Ping 检测 MySQL 数据库连接可用性。
func (c *Client) Ping(ctx context.Context) error {
	if c == nil || c.sqlDB == nil {
		return errors.New("mysql client is not initialized")
	}
	return c.sqlDB.PingContext(ctx)
}

// Close 释放底层数据库连接池。
func (c *Client) Close() error {
	if c == nil || c.sqlDB == nil {
		return nil
	}
	return c.sqlDB.Close()
}

func parseLogLevel(level string) (gormlogger.LogLevel, error) {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "silent":
		return gormlogger.Silent, nil
	case "error":
		return gormlogger.Error, nil
	case "warn":
		return gormlogger.Warn, nil
	case "info":
		return gormlogger.Info, nil
	default:
		return gormlogger.Warn, fmt.Errorf("unsupported mysql log level: %q", level)
	}
}
