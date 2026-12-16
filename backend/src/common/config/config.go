package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/shanglihong/wasteland/backend/src/utils"
)

// Config 汇总应用与基础设施的全部运行时配置。
type Config struct {
	App       AppConfig       `yaml:"app"`
	MySQL     MySQLConfig     `yaml:"mysql"`
	Redis     RedisConfig     `yaml:"redis"`
	Auth      AuthConfig      `yaml:"auth"`
	User      UserConfig      `yaml:"user"`
	Scheduler SchedulerConfig `yaml:"scheduler"`
	HotTopic  HotTopicConfig  `yaml:"hot_topic"`
	Reading   ReadingConfig   `yaml:"reading"`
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

// AuthConfig 定义认证会话、Cookie 与第三方 OAuth 配置。
type AuthConfig struct {
	CookieName       string            `yaml:"cookie_name"`
	CookieSecure     bool              `yaml:"cookie_secure"`
	SessionTTL       time.Duration     `yaml:"session_ttl"`
	SessionKeyPrefix string            `yaml:"session_key_prefix"`
	Feishu           FeishuOAuthConfig `yaml:"feishu"`
}

// FeishuOAuthConfig 定义飞书 OAuth 授权、换票与用户信息查询配置。
type FeishuOAuthConfig struct {
	AppID               string        `yaml:"app_id"`
	AppSecret           string        `yaml:"app_secret"`
	AuthorizeURL        string        `yaml:"authorize_url"`
	TokenURL            string        `yaml:"token_url"`
	UserInfoURL         string        `yaml:"user_info_url"`
	AllowedRedirectURIs []string      `yaml:"allowed_redirect_uris"`
	HTTPTimeout         time.Duration `yaml:"http_timeout"`
}

// UserConfig 定义用户域外部凭据加解密与校验配置。
type UserConfig struct {
	SecretKey string           `yaml:"secret_key"`
	WeRead    UserWeReadConfig `yaml:"weread"`
}

// UserWeReadConfig 定义微信读书官方 Agent Gateway 密钥连通性校验配置。
type UserWeReadConfig struct {
	GatewayURL   string        `yaml:"gateway_url"`
	SkillVersion string        `yaml:"skill_version"`
	HTTPTimeout  time.Duration `yaml:"http_timeout"`
}

// SchedulerConfig 定义外部定时任务 HTTP 触发入口的全局配置。
type SchedulerConfig struct {
	HTTPToken string `yaml:"http_token"`
}

// HotTopicConfig 定义热点榜单抓取与 Redis 快照缓存配置。
type HotTopicConfig struct {
	HTTPTimeout         time.Duration `yaml:"http_timeout"`
	MaxItemsPerCategory int           `yaml:"max_items_per_category"`
	SnapshotTTL         time.Duration `yaml:"snapshot_ttl"`
	SourceCacheTTL      time.Duration `yaml:"source_cache_ttl"`
	KeyPrefix           string        `yaml:"key_prefix"`
}

// ReadingConfig 定义阅读域相关子能力运行时配置。
type ReadingConfig struct {
	Rank ReadingRankConfig `yaml:"rank"`
}

// ReadingRankConfig 定义阅读榜单抓取与 Redis 快照缓存配置。
type ReadingRankConfig struct {
	HTTPTimeout         time.Duration `yaml:"http_timeout"`
	MaxItemsPerCategory int           `yaml:"max_items_per_category"`
	SnapshotTTL         time.Duration `yaml:"snapshot_ttl"`
	SourceCacheTTL      time.Duration `yaml:"source_cache_ttl"`
	KeyPrefix           string        `yaml:"key_prefix"`
}

const (
	defaultFeishuAuthorizeURL        = "https://passport.feishu.cn/suite/passport/oauth/authorize"
	defaultFeishuTokenURL            = "https://passport.feishu.cn/suite/passport/oauth/token"
	defaultFeishuUserInfoURL         = "https://passport.feishu.cn/suite/passport/oauth/userinfo"
	feishuCallbackRoutePath          = "/api/auth/lark/callback"
	defaultAuthCookieName            = "wasteland_session"
	defaultSessionKeyPrefix          = "wasteland:auth:session:"
	defaultAuthSessionTTL            = 7 * 24 * time.Hour
	defaultFeishuHTTPTimeout         = 5 * time.Second
	defaultUserWeReadGatewayURL      = "https://i.weread.qq.com/api/agent/gateway"
	defaultUserWeReadSkillVersion    = "1.0.6"
	defaultUserWeReadHTTPTimeout     = 5 * time.Second
	defaultHotTopicHTTPTimeout       = 8 * time.Second
	defaultHotTopicMaxItems          = 8
	defaultHotTopicSnapshotTTL       = 24 * time.Hour
	defaultHotTopicSourceCacheTTL    = 6 * time.Hour
	defaultHotTopicKeyPrefix         = "wasteland:hot_topics:"
	defaultReadingRankHTTPTimeout    = 8 * time.Second
	defaultReadingRankMaxItems       = 8
	defaultReadingRankSnapshotTTL    = 72 * time.Hour
	defaultReadingRankSourceCacheTTL = 24 * time.Hour
	defaultReadingRankKeyPrefix      = "wasteland:reading:ranks:"
)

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
		Auth: AuthConfig{
			CookieName:       defaultAuthCookieName,
			CookieSecure:     false,
			SessionTTL:       defaultAuthSessionTTL,
			SessionKeyPrefix: defaultSessionKeyPrefix,
			Feishu: FeishuOAuthConfig{
				AppID:               "",
				AppSecret:           "",
				AuthorizeURL:        defaultFeishuAuthorizeURL,
				TokenURL:            defaultFeishuTokenURL,
				UserInfoURL:         defaultFeishuUserInfoURL,
				AllowedRedirectURIs: nil,
				HTTPTimeout:         defaultFeishuHTTPTimeout,
			},
		},
		User: UserConfig{
			SecretKey: "",
			WeRead: UserWeReadConfig{
				GatewayURL:   defaultUserWeReadGatewayURL,
				SkillVersion: defaultUserWeReadSkillVersion,
				HTTPTimeout:  defaultUserWeReadHTTPTimeout,
			},
		},
		Scheduler: SchedulerConfig{
			HTTPToken: "",
		},
		HotTopic: HotTopicConfig{
			HTTPTimeout:         defaultHotTopicHTTPTimeout,
			MaxItemsPerCategory: defaultHotTopicMaxItems,
			SnapshotTTL:         defaultHotTopicSnapshotTTL,
			SourceCacheTTL:      defaultHotTopicSourceCacheTTL,
			KeyPrefix:           defaultHotTopicKeyPrefix,
		},
		Reading: ReadingConfig{
			Rank: ReadingRankConfig{
				HTTPTimeout:         defaultReadingRankHTTPTimeout,
				MaxItemsPerCategory: defaultReadingRankMaxItems,
				SnapshotTTL:         defaultReadingRankSnapshotTTL,
				SourceCacheTTL:      defaultReadingRankSourceCacheTTL,
				KeyPrefix:           defaultReadingRankKeyPrefix,
			},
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
	if err := c.Auth.Validate(); err != nil {
		return err
	}
	if err := c.User.Validate(); err != nil {
		return err
	}
	if err := c.Scheduler.Validate(); err != nil {
		return err
	}
	if err := c.HotTopic.Validate(); err != nil {
		return err
	}
	if err := c.Reading.Validate(); err != nil {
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

// Validate 校验认证会话与第三方 OAuth 配置合法性。
func (c AuthConfig) Validate() error {
	if !utils.IsValidCookieName(c.CookieName) {
		return fmt.Errorf("AUTH_COOKIE_NAME invalid cookie name %q", c.CookieName)
	}
	if c.SessionTTL <= 0 {
		return errors.New("AUTH_SESSION_TTL must be greater than 0")
	}
	if c.SessionKeyPrefix == "" || hasWhitespace(c.SessionKeyPrefix) {
		return errors.New("AUTH_SESSION_KEY_PREFIX must be non-empty without whitespace")
	}
	return c.Feishu.Validate()
}

// Validate 校验飞书 OAuth 客户端配置合法性；AppID 与 AppSecret 允许同时留空，但不允许半配置。
func (c FeishuOAuthConfig) Validate() error {
	if err := validateHTTPSURL("AUTH_FEISHU_AUTHORIZE_URL", c.AuthorizeURL); err != nil {
		return err
	}
	if err := validateHTTPURL("AUTH_FEISHU_TOKEN_URL", c.TokenURL); err != nil {
		return err
	}
	if err := validateHTTPURL("AUTH_FEISHU_USER_INFO_URL", c.UserInfoURL); err != nil {
		return err
	}
	if c.HTTPTimeout <= 0 {
		return errors.New("AUTH_FEISHU_HTTP_TIMEOUT must be greater than 0")
	}

	hasAppID := strings.TrimSpace(c.AppID) != ""
	hasAppSecret := c.AppSecret != ""
	if hasAppID != hasAppSecret {
		return errors.New("AUTH_FEISHU_APP_ID and AUTH_FEISHU_APP_SECRET must be both set or both empty")
	}
	if hasAppID && len(c.AllowedRedirectURIs) == 0 {
		return errors.New("AUTH_FEISHU_ALLOWED_REDIRECT_URIS must not be empty when feishu credentials are configured")
	}

	for _, rawURI := range c.AllowedRedirectURIs {
		parsed, err := parseHTTPURL("AUTH_FEISHU_ALLOWED_REDIRECT_URIS", rawURI)
		if err != nil {
			return err
		}
		if parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
			return fmt.Errorf("AUTH_FEISHU_ALLOWED_REDIRECT_URIS entry %q must not contain userinfo, query, or fragment", rawURI)
		}
		if parsed.Path != feishuCallbackRoutePath {
			return fmt.Errorf("AUTH_FEISHU_ALLOWED_REDIRECT_URIS entry %q must use path %q", rawURI, feishuCallbackRoutePath)
		}
	}
	return nil
}

// Validate 校验用户域配置合法性；SecretKey 允许留空，非空时不允许含空白字符。
func (c UserConfig) Validate() error {
	if c.SecretKey != "" && hasWhitespace(c.SecretKey) {
		return errors.New("USER_SECRET_KEY must not contain whitespace")
	}
	return c.WeRead.Validate()
}

// Validate 校验微信读书网关连通性校验配置合法性。
func (c UserWeReadConfig) Validate() error {
	if err := validateHTTPURL("USER_WEREAD_GATEWAY_URL", c.GatewayURL); err != nil {
		return err
	}
	if strings.TrimSpace(c.SkillVersion) == "" || hasWhitespace(c.SkillVersion) {
		return errors.New("USER_WEREAD_SKILL_VERSION must be non-empty without whitespace")
	}
	if c.HTTPTimeout <= 0 {
		return errors.New("USER_WEREAD_HTTP_TIMEOUT must be greater than 0")
	}
	return nil
}

// Validate 校验定时任务触发配置合法性。
func (c SchedulerConfig) Validate() error {
	if c.HTTPToken != "" && hasWhitespace(c.HTTPToken) {
		return errors.New("SCHEDULER_HTTP_TOKEN must not contain whitespace")
	}
	return nil
}

// Validate 校验热点榜单抓取与快照缓存配置合法性。
func (c HotTopicConfig) Validate() error {
	if c.HTTPTimeout <= 0 {
		return errors.New("HOT_TOPIC_HTTP_TIMEOUT must be greater than 0")
	}
	if c.MaxItemsPerCategory <= 0 {
		return errors.New("HOT_TOPIC_MAX_ITEMS_PER_CATEGORY must be greater than 0")
	}
	if c.SnapshotTTL <= 0 {
		return errors.New("HOT_TOPIC_SNAPSHOT_TTL must be greater than 0")
	}
	if c.SourceCacheTTL <= 0 {
		return errors.New("HOT_TOPIC_SOURCE_CACHE_TTL must be greater than 0")
	}
	if c.KeyPrefix == "" || hasWhitespace(c.KeyPrefix) {
		return errors.New("HOT_TOPIC_KEY_PREFIX must be non-empty without whitespace")
	}
	return nil
}

// Validate 校验阅读域配置合法性。
func (c ReadingConfig) Validate() error {
	return c.Rank.Validate()
}

// Validate 校验阅读榜单抓取与快照缓存配置合法性。
func (c ReadingRankConfig) Validate() error {
	if c.HTTPTimeout <= 0 {
		return errors.New("READING_RANK_HTTP_TIMEOUT must be greater than 0")
	}
	if c.MaxItemsPerCategory <= 0 {
		return errors.New("READING_RANK_MAX_ITEMS_PER_CATEGORY must be greater than 0")
	}
	if c.SnapshotTTL <= 0 {
		return errors.New("READING_RANK_SNAPSHOT_TTL must be greater than 0")
	}
	if c.SourceCacheTTL <= 0 {
		return errors.New("READING_RANK_SOURCE_CACHE_TTL must be greater than 0")
	}
	if c.KeyPrefix == "" || hasWhitespace(c.KeyPrefix) {
		return errors.New("READING_RANK_KEY_PREFIX must be non-empty without whitespace")
	}
	return nil
}

func validateHTTPURL(name, raw string) error {
	_, err := parseHTTPURL(name, raw)
	return err
}

func validateHTTPSURL(name, raw string) error {
	parsed, err := parseHTTPURL(name, raw)
	if err != nil {
		return err
	}
	if parsed.Scheme != "https" {
		return fmt.Errorf("%s must use https scheme, got %q", name, raw)
	}
	return nil
}

func parseHTTPURL(name, raw string) (*url.URL, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, fmt.Errorf("%s must not be empty", name)
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return nil, fmt.Errorf("%s must be a valid http or https URL, got %q", name, raw)
	}
	return parsed, nil
}

func hasWhitespace(value string) bool {
	return strings.IndexFunc(value, unicode.IsSpace) >= 0
}
