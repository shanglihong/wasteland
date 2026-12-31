package config

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/shanglihong/wasteland/backend/src/utils"
)

const feishuCallbackRoutePath = "/api/auth/lark/callback"

// Config 汇总应用与基础设施的全部运行时配置。
type Config struct {
	App       AppConfig       `yaml:"app"`
	MySQL     MySQLConfig     `yaml:"mysql"`
	Redis     RedisConfig     `yaml:"redis"`
	Auth      AuthConfig      `yaml:"auth"`
	User      UserConfig      `yaml:"user"`
	WeRead    WeReadConfig    `yaml:"weread"`
	Scheduler SchedulerConfig `yaml:"scheduler"`
	HotTopic  HotTopicConfig  `yaml:"hot_topic"`
	Reading   ReadingConfig   `yaml:"reading"`
}

// AppConfig 定义 HTTP 服务与生命周期超时配置。
type AppConfig struct {
	Host            string        `yaml:"host"`
	Port            int           `yaml:"port"`
	Mode            string        `yaml:"mode"`
	TrustedProxies  []string      `yaml:"trusted_proxies"`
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

// UserConfig 定义用户域外部凭据加解密配置。
type UserConfig struct {
	SecretKey string `yaml:"secret_key"`
}

// WeReadConfig 定义微信读书官方 Agent Gateway 共享配置（供凭据校验与个人阅读进度等能力复用）。
type WeReadConfig struct {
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
	Rank     ReadingRankConfig     `yaml:"rank"`
	Progress ReadingProgressConfig `yaml:"progress"`
	Shelf    ReadingShelfConfig    `yaml:"shelf"`
	NoteSync ReadingNoteSyncConfig `yaml:"note_sync"`
}

// ReadingNoteSyncConfig 定义外部笔记同步并发、超时及章节目录长缓存配置。
type ReadingNoteSyncConfig struct {
	UserConcurrency             int           `yaml:"user_concurrency"`
	BookConcurrency             int           `yaml:"book_concurrency"`
	PerUserTimeout              time.Duration `yaml:"per_user_timeout"`
	WeReadChapterCacheTTL       time.Duration `yaml:"weread_chapter_cache_ttl"`
	WeReadChapterCacheKeyPrefix string        `yaml:"weread_chapter_cache_key_prefix"`
}

// ReadingShelfConfig 定义书架管理与微信读书个人书架选书短缓存配置。
type ReadingShelfConfig struct {
	MaxReadingBooks      int           `yaml:"max_reading_books"`
	MaxTags              int           `yaml:"max_tags"`
	MaxConceptsPerBook   int           `yaml:"max_concepts_per_book"`
	WeReadCacheTTL       time.Duration `yaml:"weread_cache_ttl"`
	WeReadCacheKeyPrefix string        `yaml:"weread_cache_key_prefix"`
}

// ReadingRankConfig 定义阅读榜单抓取与 Redis 快照缓存配置。
type ReadingRankConfig struct {
	HTTPTimeout         time.Duration `yaml:"http_timeout"`
	MaxItemsPerCategory int           `yaml:"max_items_per_category"`
	SnapshotTTL         time.Duration `yaml:"snapshot_ttl"`
	SourceCacheTTL      time.Duration `yaml:"source_cache_ttl"`
	KeyPrefix           string        `yaml:"key_prefix"`
}

// ReadingProgressConfig 定义个人阅读进度定时同步与展示配置。
type ReadingProgressConfig struct {
	MaxItems        int `yaml:"max_items"`
	BookConcurrency int `yaml:"book_concurrency"`
	UserConcurrency int `yaml:"user_concurrency"`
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
			PoolSize:     20,
			MinIdleConns: 5,
			DialTimeout:  5 * time.Second,
			ReadTimeout:  3 * time.Second,
			WriteTimeout: 3 * time.Second,
		},
		Auth: AuthConfig{
			CookieName:       "wasteland_session",
			SessionTTL:       7 * 24 * time.Hour,
			SessionKeyPrefix: "wasteland:auth:session:",
			Feishu: FeishuOAuthConfig{
				AuthorizeURL: "https://passport.feishu.cn/suite/passport/oauth/authorize",
				TokenURL:     "https://passport.feishu.cn/suite/passport/oauth/token",
				UserInfoURL:  "https://passport.feishu.cn/suite/passport/oauth/userinfo",
				HTTPTimeout:  5 * time.Second,
			},
		},
		WeRead: WeReadConfig{
			GatewayURL:   "https://i.weread.qq.com/api/agent/gateway",
			SkillVersion: "1.0.7",
			HTTPTimeout:  5 * time.Second,
		},
		HotTopic: HotTopicConfig{
			HTTPTimeout:         8 * time.Second,
			MaxItemsPerCategory: 8,
			SnapshotTTL:         24 * time.Hour,
			SourceCacheTTL:      6 * time.Hour,
			KeyPrefix:           "wasteland:hot_topics:",
		},
		Reading: ReadingConfig{
			Rank: ReadingRankConfig{
				HTTPTimeout:         8 * time.Second,
				MaxItemsPerCategory: 8,
				SnapshotTTL:         72 * time.Hour,
				SourceCacheTTL:      24 * time.Hour,
				KeyPrefix:           "wasteland:reading:ranks:",
			},
			Progress: ReadingProgressConfig{
				MaxItems:        5,
				BookConcurrency: 3,
				UserConcurrency: 2,
			},
			Shelf: ReadingShelfConfig{
				MaxReadingBooks:      3,
				MaxTags:              7,
				MaxConceptsPerBook:   50,
				WeReadCacheTTL:       5 * time.Minute,
				WeReadCacheKeyPrefix: "wasteland:reading:weread_shelf:",
			},
			NoteSync: ReadingNoteSyncConfig{
				UserConcurrency:             2,
				BookConcurrency:             2,
				PerUserTimeout:              45 * time.Second,
				WeReadChapterCacheTTL:       7 * 24 * time.Hour,
				WeReadChapterCacheKeyPrefix: "wasteland:reading:weread_chapters:",
			},
		},
	}
}

// Validate 校验全部配置项的合法性。
func (c Config) Validate() error {
	var v validator
	v.port("APP_PORT", c.App.Port)
	v.oneOf("APP_MODE", c.App.Mode, "debug", "release", "test")
	for _, proxy := range c.App.TrustedProxies {
		if _, err := netip.ParseAddr(proxy); err != nil {
			if _, cidrErr := netip.ParsePrefix(proxy); cidrErr != nil {
				v.checkf(false, "APP_TRUSTED_PROXIES entry %q must be a valid IP or CIDR", proxy)
				break
			}
		}
	}
	v.positiveDuration("APP_SHUTDOWN_TIMEOUT", c.App.ShutdownTimeout)
	v.positiveDuration("APP_HEALTH_TIMEOUT", c.App.HealthTimeout)
	v.call(c.MySQL.Validate)
	v.call(c.Redis.Validate)
	v.call(c.Auth.Validate)
	v.call(c.User.Validate)
	v.call(c.WeRead.Validate)
	v.call(c.Scheduler.Validate)
	v.call(c.HotTopic.Validate)
	v.call(c.Reading.Validate)
	if strings.EqualFold(c.App.Mode, "release") {
		v.check(c.Auth.CookieSecure, "AUTH_COOKIE_SECURE must be true in release mode")
	}
	return v.err
}

// Validate 校验 MySQL 配置合法性。
func (c MySQLConfig) Validate() error {
	var v validator
	v.nonEmpty("MYSQL_HOST", c.Host)
	v.port("MYSQL_PORT", c.Port)
	v.nonEmpty("MYSQL_USER", c.User)
	v.nonEmpty("MYSQL_DATABASE", c.Database)
	v.positiveDuration("MYSQL_CONNECT_TIMEOUT", c.ConnectTimeout)
	v.positiveDuration("MYSQL_READ_TIMEOUT", c.ReadTimeout)
	v.positiveDuration("MYSQL_WRITE_TIMEOUT", c.WriteTimeout)
	v.nonNegInt("MYSQL_MAX_IDLE_CONNS", c.MaxIdleConns)
	v.positiveInt("MYSQL_MAX_OPEN_CONNS", c.MaxOpenConns)
	v.check(c.MaxIdleConns <= c.MaxOpenConns, "MYSQL_MAX_IDLE_CONNS must be <= MYSQL_MAX_OPEN_CONNS")
	v.nonNegDuration("MYSQL_CONN_MAX_LIFETIME", c.ConnMaxLifetime)
	v.nonNegDuration("MYSQL_CONN_MAX_IDLE_TIME", c.ConnMaxIdleTime)
	v.oneOf("MYSQL_LOG_LEVEL", c.LogLevel, "silent", "error", "warn", "info")
	return v.err
}

// Validate 校验 Redis 配置合法性。
func (c RedisConfig) Validate() error {
	var v validator
	v.nonEmpty("REDIS_HOST", c.Host)
	v.port("REDIS_PORT", c.Port)
	v.nonNegInt("REDIS_DB", c.DB)
	v.positiveInt("REDIS_POOL_SIZE", c.PoolSize)
	v.nonNegInt("REDIS_MIN_IDLE_CONNS", c.MinIdleConns)
	v.check(c.MinIdleConns <= c.PoolSize, "REDIS_MIN_IDLE_CONNS must be <= REDIS_POOL_SIZE")
	v.positiveDuration("REDIS_DIAL_TIMEOUT", c.DialTimeout)
	v.positiveDuration("REDIS_READ_TIMEOUT", c.ReadTimeout)
	v.positiveDuration("REDIS_WRITE_TIMEOUT", c.WriteTimeout)
	return v.err
}

// Validate 校验认证会话与第三方 OAuth 配置合法性。
func (c AuthConfig) Validate() error {
	var v validator
	v.checkf(utils.IsValidCookieName(c.CookieName), "AUTH_COOKIE_NAME invalid cookie name %q", c.CookieName)
	v.positiveDuration("AUTH_SESSION_TTL", c.SessionTTL)
	v.strictToken("AUTH_SESSION_KEY_PREFIX", c.SessionKeyPrefix)
	v.call(c.Feishu.Validate)
	return v.err
}

// Validate 校验飞书 OAuth 客户端配置合法性；AppID 与 AppSecret 允许同时留空，但不允许半配置。
func (c FeishuOAuthConfig) Validate() error {
	var v validator
	v.httpsURL("AUTH_FEISHU_AUTHORIZE_URL", c.AuthorizeURL)
	v.httpURL("AUTH_FEISHU_TOKEN_URL", c.TokenURL)
	v.httpURL("AUTH_FEISHU_USER_INFO_URL", c.UserInfoURL)
	v.positiveDuration("AUTH_FEISHU_HTTP_TIMEOUT", c.HTTPTimeout)

	hasAppID := strings.TrimSpace(c.AppID) != ""
	hasAppSecret := c.AppSecret != ""
	v.check(hasAppID == hasAppSecret, "AUTH_FEISHU_APP_ID and AUTH_FEISHU_APP_SECRET must be both set or both empty")
	v.check(!hasAppID || len(c.AllowedRedirectURIs) > 0, "AUTH_FEISHU_ALLOWED_REDIRECT_URIS must not be empty when feishu credentials are configured")

	for _, rawURI := range c.AllowedRedirectURIs {
		if v.err != nil {
			break
		}
		parsed, err := parseHTTPURL("AUTH_FEISHU_ALLOWED_REDIRECT_URIS", rawURI)
		if err != nil {
			return err
		}
		v.checkf(parsed.User == nil && parsed.RawQuery == "" && parsed.Fragment == "",
			"AUTH_FEISHU_ALLOWED_REDIRECT_URIS entry %q must not contain userinfo, query, or fragment", rawURI)
		v.checkf(parsed.Path == feishuCallbackRoutePath,
			"AUTH_FEISHU_ALLOWED_REDIRECT_URIS entry %q must use path %q", rawURI, feishuCallbackRoutePath)
	}
	return v.err
}

// Validate 校验用户域配置合法性；SecretKey 允许留空，非空时不允许含空白字符。
func (c UserConfig) Validate() error {
	var v validator
	v.noSpace("USER_SECRET_KEY", c.SecretKey)
	return v.err
}

// Validate 校验微信读书官方 Agent Gateway 共享配置合法性。
func (c WeReadConfig) Validate() error {
	var v validator
	v.httpURL("WEREAD_GATEWAY_URL", c.GatewayURL)
	v.strictToken("WEREAD_SKILL_VERSION", c.SkillVersion)
	v.positiveDuration("WEREAD_HTTP_TIMEOUT", c.HTTPTimeout)
	return v.err
}

// Validate 校验定时任务触发配置合法性。
func (c SchedulerConfig) Validate() error {
	var v validator
	v.noSpace("SCHEDULER_HTTP_TOKEN", c.HTTPToken)
	return v.err
}

// Validate 校验热点榜单抓取与快照缓存配置合法性。
func (c HotTopicConfig) Validate() error {
	return validateSnapshotFeedConfig("HOT_TOPIC", c.HTTPTimeout, c.MaxItemsPerCategory, c.SnapshotTTL, c.SourceCacheTTL, c.KeyPrefix)
}

// Validate 校验阅读域配置合法性。
func (c ReadingConfig) Validate() error {
	var v validator
	v.call(c.Rank.Validate)
	v.call(c.Progress.Validate)
	v.call(c.Shelf.Validate)
	v.call(c.NoteSync.Validate)
	return v.err
}

// Validate 校验外部笔记同步并发、超时与章节目录缓存配置合法性。
func (c ReadingNoteSyncConfig) Validate() error {
	var v validator
	v.positiveInt("READING_NOTE_SYNC_USER_CONCURRENCY", c.UserConcurrency)
	v.positiveInt("READING_NOTE_SYNC_BOOK_CONCURRENCY", c.BookConcurrency)
	v.positiveDuration("READING_NOTE_SYNC_PER_USER_TIMEOUT", c.PerUserTimeout)
	v.positiveDuration("READING_NOTE_SYNC_WEREAD_CHAPTER_CACHE_TTL", c.WeReadChapterCacheTTL)
	v.strictToken("READING_NOTE_SYNC_WEREAD_CHAPTER_CACHE_KEY_PREFIX", c.WeReadChapterCacheKeyPrefix)
	return v.err
}

// Validate 校验书架与微信读书短缓存配置合法性。
func (c ReadingShelfConfig) Validate() error {
	var v validator
	v.positiveInt("READING_SHELF_MAX_READING_BOOKS", c.MaxReadingBooks)
	v.positiveInt("READING_SHELF_MAX_TAGS", c.MaxTags)
	v.positiveInt("READING_SHELF_MAX_CONCEPTS_PER_BOOK", c.MaxConceptsPerBook)
	v.positiveDuration("READING_SHELF_WEREAD_CACHE_TTL", c.WeReadCacheTTL)
	v.strictToken("READING_SHELF_WEREAD_CACHE_KEY_PREFIX", c.WeReadCacheKeyPrefix)
	return v.err
}

// Validate 校验阅读榜单抓取与快照缓存配置合法性。
func (c ReadingRankConfig) Validate() error {
	return validateSnapshotFeedConfig("READING_RANK", c.HTTPTimeout, c.MaxItemsPerCategory, c.SnapshotTTL, c.SourceCacheTTL, c.KeyPrefix)
}

// Validate 校验个人阅读进度定时同步与展示配置合法性。
func (c ReadingProgressConfig) Validate() error {
	var v validator
	v.positiveInt("READING_PROGRESS_MAX_ITEMS", c.MaxItems)
	v.positiveInt("READING_PROGRESS_BOOK_CONCURRENCY", c.BookConcurrency)
	v.positiveInt("READING_PROGRESS_USER_CONCURRENCY", c.UserConcurrency)
	return v.err
}

func validateSnapshotFeedConfig(prefix string, httpTimeout time.Duration, maxItems int, snapshotTTL, sourceCacheTTL time.Duration, keyPrefix string) error {
	var v validator
	v.positiveDuration(prefix+"_HTTP_TIMEOUT", httpTimeout)
	v.positiveInt(prefix+"_MAX_ITEMS_PER_CATEGORY", maxItems)
	v.positiveDuration(prefix+"_SNAPSHOT_TTL", snapshotTTL)
	v.positiveDuration(prefix+"_SOURCE_CACHE_TTL", sourceCacheTTL)
	v.strictToken(prefix+"_KEY_PREFIX", keyPrefix)
	return v.err
}

// validator 顺序收集首个配置校验错误，消除重复的 if-return 样板。
type validator struct {
	err error
}

func (v *validator) check(ok bool, msg string) {
	if v.err == nil && !ok {
		v.err = errors.New(msg)
	}
}

func (v *validator) checkf(ok bool, format string, args ...any) {
	if v.err == nil && !ok {
		v.err = fmt.Errorf(format, args...)
	}
}

func (v *validator) call(fn func() error) {
	if v.err == nil {
		v.err = fn()
	}
}

func (v *validator) nonEmpty(name, val string) {
	v.check(strings.TrimSpace(val) != "", name+" must not be empty")
}

func (v *validator) strictToken(name, val string) {
	v.check(strings.TrimSpace(val) != "" && !utils.HasWhitespace(val), name+" must be non-empty without whitespace")
}

func (v *validator) noSpace(name, val string) {
	v.check(val == "" || !utils.HasWhitespace(val), name+" must not contain whitespace")
}

func (v *validator) positiveInt(name string, val int) {
	v.check(val > 0, name+" must be greater than 0")
}

func (v *validator) nonNegInt(name string, val int) {
	v.check(val >= 0, name+" must be >= 0")
}

func (v *validator) positiveDuration(name string, val time.Duration) {
	v.check(val > 0, name+" must be greater than 0")
}

func (v *validator) nonNegDuration(name string, val time.Duration) {
	v.check(val >= 0, name+" must be >= 0")
}

func (v *validator) port(name string, port int) {
	v.checkf(port >= 1 && port <= 65535, "%s must be between 1 and 65535, got %d", name, port)
}

func (v *validator) oneOf(name, val string, allowed ...string) {
	if v.err == nil && !slices.Contains(allowed, strings.ToLower(val)) {
		v.err = fmt.Errorf("%s invalid value %q: must be one of %s", name, val, strings.Join(allowed, ", "))
	}
}

func (v *validator) httpURL(name, raw string) {
	if v.err == nil {
		_, v.err = parseHTTPURL(name, raw)
	}
}

func (v *validator) httpsURL(name, raw string) {
	if v.err != nil {
		return
	}
	parsed, err := parseHTTPURL(name, raw)
	if err != nil {
		v.err = err
		return
	}
	v.checkf(parsed.Scheme == "https", "%s must use https scheme, got %q", name, raw)
}

func parseHTTPURL(name, raw string) (*url.URL, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, fmt.Errorf("%s must not be empty", name)
	}
	parsed, err := utils.ParseHTTPURL(raw)
	if err != nil {
		return nil, fmt.Errorf("%s must be a valid http or https URL, got %q", name, raw)
	}
	return parsed, nil
}
