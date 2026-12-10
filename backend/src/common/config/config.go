package config

import (
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"
)

// Config 汇总应用与基础设施的全部运行时配置。
type Config struct {
	App   AppConfig   `yaml:"app"`
	MySQL MySQLConfig `yaml:"mysql"`
	Redis RedisConfig `yaml:"redis"`
}

// AppConfig 定义 HTTP 服务与生命周期超时配置。
type AppConfig struct {
	Host            string        `yaml:"host"`
	Port            int           `yaml:"port"`
	Mode            string        `yaml:"mode"`
	ShutdownTimeout time.Duration `yaml:"shutdown_timeout"`
	HealthTimeout   time.Duration `yaml:"health_timeout"`
}

// Addr 返回适用于 net/http 的监听地址。
func (c AppConfig) Addr() string {
	return net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
}

// MySQLConfig 定义 MySQL 连接及连接池技术参数。
type MySQLConfig struct {
	Host            string        `yaml:"host"`
	Port            int           `yaml:"port"`
	User            string        `yaml:"user"`
	Password        string        `yaml:"password"`
	Database        string        `yaml:"database"`
	ConnectTimeout  time.Duration `yaml:"connect_timeout"`
	ReadTimeout     time.Duration `yaml:"read_timeout"`
	WriteTimeout    time.Duration `yaml:"write_timeout"`
	MaxIdleConns    int           `yaml:"max_idle_conns"`
	MaxOpenConns    int           `yaml:"max_open_conns"`
	ConnMaxLifetime time.Duration `yaml:"conn_max_lifetime"`
	ConnMaxIdleTime time.Duration `yaml:"conn_max_idle_time"`
	LogLevel        string        `yaml:"log_level"`
}

// RedisConfig 定义 Redis 连接及连接池技术参数。
type RedisConfig struct {
	Host         string        `yaml:"host"`
	Port         int           `yaml:"port"`
	Username     string        `yaml:"username"`
	Password     string        `yaml:"password"`
	DB           int           `yaml:"db"`
	PoolSize     int           `yaml:"pool_size"`
	MinIdleConns int           `yaml:"min_idle_conns"`
	DialTimeout  time.Duration `yaml:"dial_timeout"`
	ReadTimeout  time.Duration `yaml:"read_timeout"`
	WriteTimeout time.Duration `yaml:"write_timeout"`
}

// Addr 返回 Redis 节点地址。
func (c RedisConfig) Addr() string {
	return net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
}

// DefaultConfig 返回默认配置值。
func DefaultConfig() Config {
	return Config{
		App: AppConfig{
			Host:            "0.0.0.0",
			Port:            8080,
			Mode:            "debug",
			ShutdownTimeout: 10 * time.Second,
			HealthTimeout:   3 * time.Second,
		},
		MySQL: MySQLConfig{
			Host:            "127.0.0.1",
			Port:            3306,
			User:            "root",
			Password:        "",
			Database:        "wasteland",
			ConnectTimeout:  5 * time.Second,
			ReadTimeout:     5 * time.Second,
			WriteTimeout:    5 * time.Second,
			MaxIdleConns:    10,
			MaxOpenConns:    50,
			ConnMaxLifetime: 30 * time.Minute,
			ConnMaxIdleTime: 10 * time.Minute,
			LogLevel:        "warn",
		},
		Redis: RedisConfig{
			Host:         "127.0.0.1",
			Port:         6379,
			Username:     "",
			Password:     "",
			DB:           0,
			PoolSize:     20,
			MinIdleConns: 5,
			DialTimeout:  5 * time.Second,
			ReadTimeout:  3 * time.Second,
			WriteTimeout: 3 * time.Second,
		},
	}
}

// Validate 校验全部配置项的合法性。
func (c Config) Validate() error {
	if err := validatePort("APP_PORT", c.App.Port); err != nil {
		return err
	}
	switch strings.ToLower(c.App.Mode) {
	case "debug", "release", "test":
	default:
		return fmt.Errorf("APP_MODE invalid value %q: must be one of debug, release, test", c.App.Mode)
	}
	if c.App.ShutdownTimeout <= 0 {
		return errors.New("APP_SHUTDOWN_TIMEOUT must be greater than 0")
	}
	if c.App.HealthTimeout <= 0 {
		return errors.New("APP_HEALTH_TIMEOUT must be greater than 0")
	}

	if err := c.MySQL.Validate(); err != nil {
		return err
	}
	if err := c.Redis.Validate(); err != nil {
		return err
	}
	return nil
}

// Validate 校验 MySQL 配置合法性。
func (c MySQLConfig) Validate() error {
	if strings.TrimSpace(c.Host) == "" {
		return errors.New("MYSQL_HOST must not be empty")
	}
	if err := validatePort("MYSQL_PORT", c.Port); err != nil {
		return err
	}
	if strings.TrimSpace(c.User) == "" {
		return errors.New("MYSQL_USER must not be empty")
	}
	if strings.TrimSpace(c.Database) == "" {
		return errors.New("MYSQL_DATABASE must not be empty")
	}
	if c.ConnectTimeout <= 0 {
		return errors.New("MYSQL_CONNECT_TIMEOUT must be greater than 0")
	}
	if c.ReadTimeout <= 0 {
		return errors.New("MYSQL_READ_TIMEOUT must be greater than 0")
	}
	if c.WriteTimeout <= 0 {
		return errors.New("MYSQL_WRITE_TIMEOUT must be greater than 0")
	}
	if c.MaxIdleConns < 0 {
		return errors.New("MYSQL_MAX_IDLE_CONNS must be >= 0")
	}
	if c.MaxOpenConns <= 0 {
		return errors.New("MYSQL_MAX_OPEN_CONNS must be greater than 0")
	}
	if c.MaxIdleConns > c.MaxOpenConns {
		return errors.New("MYSQL_MAX_IDLE_CONNS must be <= MYSQL_MAX_OPEN_CONNS")
	}
	if c.ConnMaxLifetime < 0 {
		return errors.New("MYSQL_CONN_MAX_LIFETIME must be >= 0")
	}
	if c.ConnMaxIdleTime < 0 {
		return errors.New("MYSQL_CONN_MAX_IDLE_TIME must be >= 0")
	}
	switch strings.ToLower(c.LogLevel) {
	case "silent", "error", "warn", "info":
	default:
		return fmt.Errorf("MYSQL_LOG_LEVEL invalid value %q: must be one of silent, error, warn, info", c.LogLevel)
	}
	return nil
}

// Validate 校验 Redis 配置合法性。
func (c RedisConfig) Validate() error {
	if strings.TrimSpace(c.Host) == "" {
		return errors.New("REDIS_HOST must not be empty")
	}
	if err := validatePort("REDIS_PORT", c.Port); err != nil {
		return err
	}
	if c.DB < 0 {
		return errors.New("REDIS_DB must be >= 0")
	}
	if c.PoolSize <= 0 {
		return errors.New("REDIS_POOL_SIZE must be greater than 0")
	}
	if c.MinIdleConns < 0 {
		return errors.New("REDIS_MIN_IDLE_CONNS must be >= 0")
	}
	if c.MinIdleConns > c.PoolSize {
		return errors.New("REDIS_MIN_IDLE_CONNS must be <= REDIS_POOL_SIZE")
	}
	if c.DialTimeout <= 0 {
		return errors.New("REDIS_DIAL_TIMEOUT must be greater than 0")
	}
	if c.ReadTimeout <= 0 {
		return errors.New("REDIS_READ_TIMEOUT must be greater than 0")
	}
	if c.WriteTimeout <= 0 {
		return errors.New("REDIS_WRITE_TIMEOUT must be greater than 0")
	}
	return nil
}

func validatePort(name string, port int) error {
	if port < 1 || port > 65535 {
		return fmt.Errorf("%s must be between 1 and 65535, got %d", name, port)
	}
	return nil
}
