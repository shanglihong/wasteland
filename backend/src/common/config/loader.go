package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/goccy/go-yaml"
)

const envConfigFile = "CONFIG_FILE"

var defaultLocalConfigFiles = []string{
	"config.dev.yaml",
	"config.local.yaml",
	"config.yaml",
}

// Load 按“默认值 -> YAML 配置文件 -> 进程环境变量覆盖”的顺序加载并校验完整配置。
// 未传入路径时：若设置了 CONFIG_FILE 环境变量则严格只加载该文件（不存在报错）；
// 否则按 config.dev.yaml -> config.local.yaml -> config.yaml 顺序叠加加载当前目录中存在的文件。
func Load(configFiles ...string) (Config, error) {
	cfg := DefaultConfig()

	var (
		paths    = configFiles
		required = true
	)
	if len(paths) == 0 {
		if envPath := strings.TrimSpace(os.Getenv(envConfigFile)); envPath != "" {
			paths = []string{envPath}
		} else {
			paths = defaultLocalConfigFiles
			required = false
		}
	}
	for _, path := range paths {
		if err := mergeYAMLFile(&cfg, path, required); err != nil {
			return Config{}, err
		}
	}
	return finalizeConfig(cfg)
}

// LoadFromEnv 仅基于默认值与当前进程环境变量解析并校验完整配置。
func LoadFromEnv() (Config, error) {
	return finalizeConfig(DefaultConfig())
}

func finalizeConfig(cfg Config) (Config, error) {
	if err := applyEnvOverrides(&cfg); err != nil {
		return Config{}, err
	}
	normalize(&cfg)
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func mergeYAMLFile(cfg *Config, path string, required bool) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if !required && errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("read config file %q: %w", path, err)
	}
	if len(strings.TrimSpace(string(data))) == 0 {
		return nil
	}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return fmt.Errorf("parse yaml config file %q: %w", path, err)
	}
	return nil
}

func applyEnvOverrides(cfg *Config) error {
	var env envLoader

	env.str("APP_HOST", &cfg.App.Host)
	env.integer("APP_PORT", &cfg.App.Port)
	env.str("APP_MODE", &cfg.App.Mode)
	env.slice("APP_TRUSTED_PROXIES", &cfg.App.TrustedProxies)
	env.duration("APP_SHUTDOWN_TIMEOUT", &cfg.App.ShutdownTimeout)
	env.duration("APP_HEALTH_TIMEOUT", &cfg.App.HealthTimeout)

	env.str("MYSQL_HOST", &cfg.MySQL.Host)
	env.integer("MYSQL_PORT", &cfg.MySQL.Port)
	env.str("MYSQL_USER", &cfg.MySQL.User)
	env.raw("MYSQL_PASSWORD", &cfg.MySQL.Password)
	env.str("MYSQL_DATABASE", &cfg.MySQL.Database)
	env.duration("MYSQL_CONNECT_TIMEOUT", &cfg.MySQL.ConnectTimeout)
	env.duration("MYSQL_READ_TIMEOUT", &cfg.MySQL.ReadTimeout)
	env.duration("MYSQL_WRITE_TIMEOUT", &cfg.MySQL.WriteTimeout)
	env.integer("MYSQL_MAX_IDLE_CONNS", &cfg.MySQL.MaxIdleConns)
	env.integer("MYSQL_MAX_OPEN_CONNS", &cfg.MySQL.MaxOpenConns)
	env.duration("MYSQL_CONN_MAX_LIFETIME", &cfg.MySQL.ConnMaxLifetime)
	env.duration("MYSQL_CONN_MAX_IDLE_TIME", &cfg.MySQL.ConnMaxIdleTime)
	env.str("MYSQL_LOG_LEVEL", &cfg.MySQL.LogLevel)

	env.str("REDIS_HOST", &cfg.Redis.Host)
	env.integer("REDIS_PORT", &cfg.Redis.Port)
	env.raw("REDIS_USERNAME", &cfg.Redis.Username)
	env.raw("REDIS_PASSWORD", &cfg.Redis.Password)
	env.integer("REDIS_DB", &cfg.Redis.DB)
	env.integer("REDIS_POOL_SIZE", &cfg.Redis.PoolSize)
	env.integer("REDIS_MIN_IDLE_CONNS", &cfg.Redis.MinIdleConns)
	env.duration("REDIS_DIAL_TIMEOUT", &cfg.Redis.DialTimeout)
	env.duration("REDIS_READ_TIMEOUT", &cfg.Redis.ReadTimeout)
	env.duration("REDIS_WRITE_TIMEOUT", &cfg.Redis.WriteTimeout)

	env.str("AUTH_COOKIE_NAME", &cfg.Auth.CookieName)
	env.boolean("AUTH_COOKIE_SECURE", &cfg.Auth.CookieSecure)
	env.duration("AUTH_SESSION_TTL", &cfg.Auth.SessionTTL)
	env.str("AUTH_SESSION_KEY_PREFIX", &cfg.Auth.SessionKeyPrefix)
	env.str("AUTH_FEISHU_APP_ID", &cfg.Auth.Feishu.AppID)
	env.raw("AUTH_FEISHU_APP_SECRET", &cfg.Auth.Feishu.AppSecret)
	env.str("AUTH_FEISHU_AUTHORIZE_URL", &cfg.Auth.Feishu.AuthorizeURL)
	env.str("AUTH_FEISHU_TOKEN_URL", &cfg.Auth.Feishu.TokenURL)
	env.str("AUTH_FEISHU_USER_INFO_URL", &cfg.Auth.Feishu.UserInfoURL)
	env.slice("AUTH_FEISHU_ALLOWED_REDIRECT_URIS", &cfg.Auth.Feishu.AllowedRedirectURIs)
	env.duration("AUTH_FEISHU_HTTP_TIMEOUT", &cfg.Auth.Feishu.HTTPTimeout)

	env.raw("USER_SECRET_KEY", &cfg.User.SecretKey)
	// 向下兼容旧 USER_WEREAD_* 环境变量，若同时设置了 WEREAD_* 则以 WEREAD_* 为准。
	env.str("USER_WEREAD_GATEWAY_URL", &cfg.WeRead.GatewayURL)
	env.str("USER_WEREAD_SKILL_VERSION", &cfg.WeRead.SkillVersion)
	env.duration("USER_WEREAD_HTTP_TIMEOUT", &cfg.WeRead.HTTPTimeout)
	env.str("WEREAD_GATEWAY_URL", &cfg.WeRead.GatewayURL)
	env.str("WEREAD_SKILL_VERSION", &cfg.WeRead.SkillVersion)
	env.duration("WEREAD_HTTP_TIMEOUT", &cfg.WeRead.HTTPTimeout)

	env.raw("SCHEDULER_HTTP_TOKEN", &cfg.Scheduler.HTTPToken)

	env.duration("HOT_TOPIC_HTTP_TIMEOUT", &cfg.HotTopic.HTTPTimeout)
	env.integer("HOT_TOPIC_MAX_ITEMS_PER_CATEGORY", &cfg.HotTopic.MaxItemsPerCategory)
	env.duration("HOT_TOPIC_SNAPSHOT_TTL", &cfg.HotTopic.SnapshotTTL)
	env.duration("HOT_TOPIC_SOURCE_CACHE_TTL", &cfg.HotTopic.SourceCacheTTL)
	env.str("HOT_TOPIC_KEY_PREFIX", &cfg.HotTopic.KeyPrefix)

	env.duration("READING_RANK_HTTP_TIMEOUT", &cfg.Reading.Rank.HTTPTimeout)
	env.integer("READING_RANK_MAX_ITEMS_PER_CATEGORY", &cfg.Reading.Rank.MaxItemsPerCategory)
	env.duration("READING_RANK_SNAPSHOT_TTL", &cfg.Reading.Rank.SnapshotTTL)
	env.duration("READING_RANK_SOURCE_CACHE_TTL", &cfg.Reading.Rank.SourceCacheTTL)
	env.str("READING_RANK_KEY_PREFIX", &cfg.Reading.Rank.KeyPrefix)

	env.integer("READING_PROGRESS_MAX_ITEMS", &cfg.Reading.Progress.MaxItems)
	env.integer("READING_PROGRESS_BOOK_CONCURRENCY", &cfg.Reading.Progress.BookConcurrency)
	env.integer("READING_PROGRESS_USER_CONCURRENCY", &cfg.Reading.Progress.UserConcurrency)

	env.integer("READING_SHELF_MAX_READING_BOOKS", &cfg.Reading.Shelf.MaxReadingBooks)
	env.integer("READING_SHELF_MAX_TAGS", &cfg.Reading.Shelf.MaxTags)
	env.integer("READING_SHELF_MAX_CONCEPTS_PER_BOOK", &cfg.Reading.Shelf.MaxConceptsPerBook)
	env.duration("READING_SHELF_WEREAD_CACHE_TTL", &cfg.Reading.Shelf.WeReadCacheTTL)
	env.str("READING_SHELF_WEREAD_CACHE_KEY_PREFIX", &cfg.Reading.Shelf.WeReadCacheKeyPrefix)

	env.integer("READING_NOTE_SYNC_USER_CONCURRENCY", &cfg.Reading.NoteSync.UserConcurrency)
	env.integer("READING_NOTE_SYNC_BOOK_CONCURRENCY", &cfg.Reading.NoteSync.BookConcurrency)
	env.duration("READING_NOTE_SYNC_PER_USER_TIMEOUT", &cfg.Reading.NoteSync.PerUserTimeout)
	env.duration("READING_NOTE_SYNC_WEREAD_CHAPTER_CACHE_TTL", &cfg.Reading.NoteSync.WeReadChapterCacheTTL)
	env.str("READING_NOTE_SYNC_WEREAD_CHAPTER_CACHE_KEY_PREFIX", &cfg.Reading.NoteSync.WeReadChapterCacheKeyPrefix)

	return env.err
}

func normalize(cfg *Config) {
	trimStrings(
		&cfg.App.Host,
		&cfg.App.Mode,
		&cfg.MySQL.Host,
		&cfg.MySQL.User,
		&cfg.MySQL.Database,
		&cfg.MySQL.LogLevel,
		&cfg.Redis.Host,
		&cfg.Auth.CookieName,
		&cfg.Auth.SessionKeyPrefix,
		&cfg.Auth.Feishu.AppID,
		&cfg.Auth.Feishu.AuthorizeURL,
		&cfg.Auth.Feishu.TokenURL,
		&cfg.Auth.Feishu.UserInfoURL,
		&cfg.WeRead.GatewayURL,
		&cfg.WeRead.SkillVersion,
		&cfg.HotTopic.KeyPrefix,
		&cfg.Reading.Rank.KeyPrefix,
		&cfg.Reading.Shelf.WeReadCacheKeyPrefix,
		&cfg.Reading.NoteSync.WeReadChapterCacheKeyPrefix,
	)
	cfg.App.Mode = strings.ToLower(cfg.App.Mode)
	cfg.App.TrustedProxies = normalizeStringSlice(cfg.App.TrustedProxies)
	cfg.MySQL.LogLevel = strings.ToLower(cfg.MySQL.LogLevel)
	cfg.Auth.Feishu.AllowedRedirectURIs = normalizeStringSlice(cfg.Auth.Feishu.AllowedRedirectURIs)
}

func trimStrings(targets ...*string) {
	for _, s := range targets {
		*s = strings.TrimSpace(*s)
	}
}

type envLoader struct {
	err error
}

func (e *envLoader) str(key string, target *string) {
	if e.err != nil {
		return
	}
	if val, ok := os.LookupEnv(key); ok {
		if trimmed := strings.TrimSpace(val); trimmed != "" {
			*target = trimmed
		}
	}
}

func (e *envLoader) raw(key string, target *string) {
	if e.err != nil {
		return
	}
	if val, ok := os.LookupEnv(key); ok {
		*target = val
	}
}

func (e *envLoader) slice(key string, target *[]string) {
	if e.err != nil {
		return
	}
	if val, ok := os.LookupEnv(key); ok && strings.TrimSpace(val) != "" {
		*target = normalizeStringSlice(strings.Split(val, ","))
	}
}

func (e *envLoader) integer(key string, target *int) {
	parseEnvInto(e, key, target, "int", strconv.Atoi)
}

func (e *envLoader) duration(key string, target *time.Duration) {
	parseEnvInto(e, key, target, "duration", time.ParseDuration)
}

func (e *envLoader) boolean(key string, target *bool) {
	parseEnvInto(e, key, target, "bool", strconv.ParseBool)
}

func parseEnvInto[T any](e *envLoader, key string, target *T, kind string, parse func(string) (T, error)) {
	if e.err != nil {
		return
	}
	val, ok := os.LookupEnv(key)
	if !ok {
		return
	}
	trimmed := strings.TrimSpace(val)
	if trimmed == "" {
		return
	}
	parsed, err := parse(trimmed)
	if err != nil {
		e.err = fmt.Errorf("parse %s as %s: %w", key, kind, err)
		return
	}
	*target = parsed
}

func normalizeStringSlice(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	out := make([]string, 0, len(values))
	for _, v := range values {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
