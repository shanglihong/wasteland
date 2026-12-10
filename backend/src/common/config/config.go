package config

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config 汇总应用与基础设施的全部运行时配置。
type Config struct {
	App   AppConfig
	MySQL MySQLConfig
	Redis RedisConfig
}

// AppConfig 定义 HTTP 服务与生命周期超时配置。
type AppConfig struct {
	Host            string
	Port            int
	Mode            string
	ShutdownTimeout time.Duration
	HealthTimeout   time.Duration
}

// Addr 返回适用于 net/http 的监听地址。
func (c AppConfig) Addr() string {
	return net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
}

// MySQLConfig 定义 MySQL 连接及连接池技术参数。
type MySQLConfig struct {
	Host            string
	Port            int
	User            string
	Password        string
	Database        string
	ConnectTimeout  time.Duration
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	MaxIdleConns    int
	MaxOpenConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
	LogLevel        string
}

// RedisConfig 定义 Redis 连接及连接池技术参数。
type RedisConfig struct {
	Host         string
	Port         int
	Username     string
	Password     string
	DB           int
	PoolSize     int
	MinIdleConns int
	DialTimeout  time.Duration
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

// Addr 返回 Redis 节点地址。
func (c RedisConfig) Addr() string {
	return net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
}

// Load 优先加载 .env 文件（若不存在则忽略），再从环境变量解析并校验完整配置。
func Load(envFiles ...string) (Config, error) {
	if len(envFiles) == 0 {
		if err := godotenv.Load(".env"); err != nil && !errors.Is(err, os.ErrNotExist) {
			return Config{}, fmt.Errorf("load .env file: %w", err)
		}
	} else {
		if err := godotenv.Load(envFiles...); err != nil {
			return Config{}, fmt.Errorf("load env files: %w", err)
		}
	}
	return LoadFromEnv()
}

// LoadFromEnv 仅从当前进程环境变量解析并校验完整配置。
func LoadFromEnv() (Config, error) {
	var cfg Config
	var err error

	cfg.App.Host = getEnvString("APP_HOST", "0.0.0.0")
	if cfg.App.Port, err = getEnvInt("APP_PORT", 8080); err != nil {
		return Config{}, err
	}
	cfg.App.Mode = strings.ToLower(getEnvString("APP_MODE", "debug"))
	if cfg.App.ShutdownTimeout, err = getEnvDuration("APP_SHUTDOWN_TIMEOUT", 10*time.Second); err != nil {
		return Config{}, err
	}
	if cfg.App.HealthTimeout, err = getEnvDuration("APP_HEALTH_TIMEOUT", 3*time.Second); err != nil {
		return Config{}, err
	}

	cfg.MySQL.Host = getEnvString("MYSQL_HOST", "127.0.0.1")
	if cfg.MySQL.Port, err = getEnvInt("MYSQL_PORT", 3306); err != nil {
		return Config{}, err
	}
	cfg.MySQL.User = getEnvString("MYSQL_USER", "root")
	cfg.MySQL.Password = os.Getenv("MYSQL_PASSWORD")
	cfg.MySQL.Database = getEnvString("MYSQL_DATABASE", "wasteland")
	if cfg.MySQL.ConnectTimeout, err = getEnvDuration("MYSQL_CONNECT_TIMEOUT", 5*time.Second); err != nil {
		return Config{}, err
	}
	if cfg.MySQL.ReadTimeout, err = getEnvDuration("MYSQL_READ_TIMEOUT", 5*time.Second); err != nil {
		return Config{}, err
	}
	if cfg.MySQL.WriteTimeout, err = getEnvDuration("MYSQL_WRITE_TIMEOUT", 5*time.Second); err != nil {
		return Config{}, err
	}
	if cfg.MySQL.MaxIdleConns, err = getEnvInt("MYSQL_MAX_IDLE_CONNS", 10); err != nil {
		return Config{}, err
	}
	if cfg.MySQL.MaxOpenConns, err = getEnvInt("MYSQL_MAX_OPEN_CONNS", 50); err != nil {
		return Config{}, err
	}
	if cfg.MySQL.ConnMaxLifetime, err = getEnvDuration("MYSQL_CONN_MAX_LIFETIME", 30*time.Minute); err != nil {
		return Config{}, err
	}
	if cfg.MySQL.ConnMaxIdleTime, err = getEnvDuration("MYSQL_CONN_MAX_IDLE_TIME", 10*time.Minute); err != nil {
		return Config{}, err
	}
	cfg.MySQL.LogLevel = strings.ToLower(getEnvString("MYSQL_LOG_LEVEL", "warn"))

	cfg.Redis.Host = getEnvString("REDIS_HOST", "127.0.0.1")
	if cfg.Redis.Port, err = getEnvInt("REDIS_PORT", 6379); err != nil {
		return Config{}, err
	}
	cfg.Redis.Username = os.Getenv("REDIS_USERNAME")
	cfg.Redis.Password = os.Getenv("REDIS_PASSWORD")
	if cfg.Redis.DB, err = getEnvInt("REDIS_DB", 0); err != nil {
		return Config{}, err
	}
	if cfg.Redis.PoolSize, err = getEnvInt("REDIS_POOL_SIZE", 20); err != nil {
		return Config{}, err
	}
	if cfg.Redis.MinIdleConns, err = getEnvInt("REDIS_MIN_IDLE_CONNS", 5); err != nil {
		return Config{}, err
	}
	if cfg.Redis.DialTimeout, err = getEnvDuration("REDIS_DIAL_TIMEOUT", 5*time.Second); err != nil {
		return Config{}, err
	}
	if cfg.Redis.ReadTimeout, err = getEnvDuration("REDIS_READ_TIMEOUT", 3*time.Second); err != nil {
		return Config{}, err
	}
	if cfg.Redis.WriteTimeout, err = getEnvDuration("REDIS_WRITE_TIMEOUT", 3*time.Second); err != nil {
		return Config{}, err
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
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

func getEnvString(key, fallback string) string {
	val, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(val) == "" {
		return fallback
	}
	return strings.TrimSpace(val)
}

func getEnvInt(key string, fallback int) (int, error) {
	val, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(val) == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(strings.TrimSpace(val))
	if err != nil {
		return 0, fmt.Errorf("parse %s as int: %w", key, err)
	}
	return parsed, nil
}

func getEnvDuration(key string, fallback time.Duration) (time.Duration, error) {
	val, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(val) == "" {
		return fallback, nil
	}
	parsed, err := time.ParseDuration(strings.TrimSpace(val))
	if err != nil {
		return 0, fmt.Errorf("parse %s as duration: %w", key, err)
	}
	return parsed, nil
}
