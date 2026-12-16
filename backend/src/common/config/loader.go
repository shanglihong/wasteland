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

const (
	envConfigFile = "CONFIG_FILE"
)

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

	if len(configFiles) > 0 {
		for _, path := range configFiles {
			if err := mergeYAMLFile(&cfg, path, true); err != nil {
				return Config{}, err
			}
		}
	} else if envPath := strings.TrimSpace(os.Getenv(envConfigFile)); envPath != "" {
		if err := mergeYAMLFile(&cfg, envPath, true); err != nil {
			return Config{}, err
		}
	} else {
		for _, path := range defaultLocalConfigFiles {
			if err := mergeYAMLFile(&cfg, path, false); err != nil {
				return Config{}, err
			}
		}
	}

	if err := applyEnvOverrides(&cfg); err != nil {
		return Config{}, err
	}
	normalize(&cfg)
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// LoadFromEnv 仅基于默认值与当前进程环境变量解析并校验完整配置。
func LoadFromEnv() (Config, error) {
	cfg := DefaultConfig()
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
	var err error

	overrideEnvString("APP_HOST", &cfg.App.Host)
	if err = overrideEnvInt("APP_PORT", &cfg.App.Port); err != nil {
		return err
	}
	overrideEnvString("APP_MODE", &cfg.App.Mode)
	if err = overrideEnvDuration("APP_SHUTDOWN_TIMEOUT", &cfg.App.ShutdownTimeout); err != nil {
		return err
	}
	if err = overrideEnvDuration("APP_HEALTH_TIMEOUT", &cfg.App.HealthTimeout); err != nil {
		return err
	}

	overrideEnvString("MYSQL_HOST", &cfg.MySQL.Host)
	if err = overrideEnvInt("MYSQL_PORT", &cfg.MySQL.Port); err != nil {
		return err
	}
	overrideEnvString("MYSQL_USER", &cfg.MySQL.User)
	overrideEnvRawString("MYSQL_PASSWORD", &cfg.MySQL.Password)
	overrideEnvString("MYSQL_DATABASE", &cfg.MySQL.Database)
	if err = overrideEnvDuration("MYSQL_CONNECT_TIMEOUT", &cfg.MySQL.ConnectTimeout); err != nil {
		return err
	}
	if err = overrideEnvDuration("MYSQL_READ_TIMEOUT", &cfg.MySQL.ReadTimeout); err != nil {
		return err
	}
	if err = overrideEnvDuration("MYSQL_WRITE_TIMEOUT", &cfg.MySQL.WriteTimeout); err != nil {
		return err
	}
	if err = overrideEnvInt("MYSQL_MAX_IDLE_CONNS", &cfg.MySQL.MaxIdleConns); err != nil {
		return err
	}
	if err = overrideEnvInt("MYSQL_MAX_OPEN_CONNS", &cfg.MySQL.MaxOpenConns); err != nil {
		return err
	}
	if err = overrideEnvDuration("MYSQL_CONN_MAX_LIFETIME", &cfg.MySQL.ConnMaxLifetime); err != nil {
		return err
	}
	if err = overrideEnvDuration("MYSQL_CONN_MAX_IDLE_TIME", &cfg.MySQL.ConnMaxIdleTime); err != nil {
		return err
	}
	overrideEnvString("MYSQL_LOG_LEVEL", &cfg.MySQL.LogLevel)

	overrideEnvString("REDIS_HOST", &cfg.Redis.Host)
	if err = overrideEnvInt("REDIS_PORT", &cfg.Redis.Port); err != nil {
		return err
	}
	overrideEnvRawString("REDIS_USERNAME", &cfg.Redis.Username)
	overrideEnvRawString("REDIS_PASSWORD", &cfg.Redis.Password)
	if err = overrideEnvInt("REDIS_DB", &cfg.Redis.DB); err != nil {
		return err
	}
	if err = overrideEnvInt("REDIS_POOL_SIZE", &cfg.Redis.PoolSize); err != nil {
		return err
	}
	if err = overrideEnvInt("REDIS_MIN_IDLE_CONNS", &cfg.Redis.MinIdleConns); err != nil {
		return err
	}
	if err = overrideEnvDuration("REDIS_DIAL_TIMEOUT", &cfg.Redis.DialTimeout); err != nil {
		return err
	}
	if err = overrideEnvDuration("REDIS_READ_TIMEOUT", &cfg.Redis.ReadTimeout); err != nil {
		return err
	}
	if err = overrideEnvDuration("REDIS_WRITE_TIMEOUT", &cfg.Redis.WriteTimeout); err != nil {
		return err
	}

	overrideEnvString("AUTH_COOKIE_NAME", &cfg.Auth.CookieName)
	if err = overrideEnvBool("AUTH_COOKIE_SECURE", &cfg.Auth.CookieSecure); err != nil {
		return err
	}
	if err = overrideEnvDuration("AUTH_SESSION_TTL", &cfg.Auth.SessionTTL); err != nil {
		return err
	}
	overrideEnvString("AUTH_SESSION_KEY_PREFIX", &cfg.Auth.SessionKeyPrefix)
	overrideEnvString("AUTH_FEISHU_APP_ID", &cfg.Auth.Feishu.AppID)
	overrideEnvRawString("AUTH_FEISHU_APP_SECRET", &cfg.Auth.Feishu.AppSecret)
	overrideEnvString("AUTH_FEISHU_AUTHORIZE_URL", &cfg.Auth.Feishu.AuthorizeURL)
	overrideEnvString("AUTH_FEISHU_TOKEN_URL", &cfg.Auth.Feishu.TokenURL)
	overrideEnvString("AUTH_FEISHU_USER_INFO_URL", &cfg.Auth.Feishu.UserInfoURL)
	overrideEnvStringSlice("AUTH_FEISHU_ALLOWED_REDIRECT_URIS", &cfg.Auth.Feishu.AllowedRedirectURIs)
	if err = overrideEnvDuration("AUTH_FEISHU_HTTP_TIMEOUT", &cfg.Auth.Feishu.HTTPTimeout); err != nil {
		return err
	}

	overrideEnvRawString("USER_SECRET_KEY", &cfg.User.SecretKey)
	overrideEnvString("USER_WEREAD_GATEWAY_URL", &cfg.User.WeRead.GatewayURL)
	overrideEnvString("USER_WEREAD_SKILL_VERSION", &cfg.User.WeRead.SkillVersion)
	if err = overrideEnvDuration("USER_WEREAD_HTTP_TIMEOUT", &cfg.User.WeRead.HTTPTimeout); err != nil {
		return err
	}

	overrideEnvRawString("SCHEDULER_HTTP_TOKEN", &cfg.Scheduler.HTTPToken)

	if err = overrideEnvDuration("HOT_TOPIC_HTTP_TIMEOUT", &cfg.HotTopic.HTTPTimeout); err != nil {
		return err
	}
	if err = overrideEnvInt("HOT_TOPIC_MAX_ITEMS_PER_CATEGORY", &cfg.HotTopic.MaxItemsPerCategory); err != nil {
		return err
	}
	if err = overrideEnvDuration("HOT_TOPIC_SNAPSHOT_TTL", &cfg.HotTopic.SnapshotTTL); err != nil {
		return err
	}
	if err = overrideEnvDuration("HOT_TOPIC_SOURCE_CACHE_TTL", &cfg.HotTopic.SourceCacheTTL); err != nil {
		return err
	}
	overrideEnvString("HOT_TOPIC_KEY_PREFIX", &cfg.HotTopic.KeyPrefix)

	if err = overrideEnvDuration("READING_RANK_HTTP_TIMEOUT", &cfg.Reading.Rank.HTTPTimeout); err != nil {
		return err
	}
	if err = overrideEnvInt("READING_RANK_MAX_ITEMS_PER_CATEGORY", &cfg.Reading.Rank.MaxItemsPerCategory); err != nil {
		return err
	}
	if err = overrideEnvDuration("READING_RANK_SNAPSHOT_TTL", &cfg.Reading.Rank.SnapshotTTL); err != nil {
		return err
	}
	if err = overrideEnvDuration("READING_RANK_SOURCE_CACHE_TTL", &cfg.Reading.Rank.SourceCacheTTL); err != nil {
		return err
	}
	overrideEnvString("READING_RANK_KEY_PREFIX", &cfg.Reading.Rank.KeyPrefix)

	return nil
}

func normalize(cfg *Config) {
	cfg.App.Host = strings.TrimSpace(cfg.App.Host)
	cfg.App.Mode = strings.ToLower(strings.TrimSpace(cfg.App.Mode))
	cfg.MySQL.Host = strings.TrimSpace(cfg.MySQL.Host)
	cfg.MySQL.User = strings.TrimSpace(cfg.MySQL.User)
	cfg.MySQL.Database = strings.TrimSpace(cfg.MySQL.Database)
	cfg.MySQL.LogLevel = strings.ToLower(strings.TrimSpace(cfg.MySQL.LogLevel))
	cfg.Redis.Host = strings.TrimSpace(cfg.Redis.Host)
	cfg.Auth.CookieName = strings.TrimSpace(cfg.Auth.CookieName)
	cfg.Auth.SessionKeyPrefix = strings.TrimSpace(cfg.Auth.SessionKeyPrefix)
	cfg.Auth.Feishu.AppID = strings.TrimSpace(cfg.Auth.Feishu.AppID)
	cfg.Auth.Feishu.AuthorizeURL = strings.TrimSpace(cfg.Auth.Feishu.AuthorizeURL)
	cfg.Auth.Feishu.TokenURL = strings.TrimSpace(cfg.Auth.Feishu.TokenURL)
	cfg.Auth.Feishu.UserInfoURL = strings.TrimSpace(cfg.Auth.Feishu.UserInfoURL)
	cfg.Auth.Feishu.AllowedRedirectURIs = normalizeStringSlice(cfg.Auth.Feishu.AllowedRedirectURIs)
	cfg.User.WeRead.GatewayURL = strings.TrimSpace(cfg.User.WeRead.GatewayURL)
	cfg.User.WeRead.SkillVersion = strings.TrimSpace(cfg.User.WeRead.SkillVersion)
	cfg.HotTopic.KeyPrefix = strings.TrimSpace(cfg.HotTopic.KeyPrefix)
	cfg.Reading.Rank.KeyPrefix = strings.TrimSpace(cfg.Reading.Rank.KeyPrefix)
}

func overrideEnvString(key string, target *string) {
	if val, ok := os.LookupEnv(key); ok && strings.TrimSpace(val) != "" {
		*target = strings.TrimSpace(val)
	}
}

func overrideEnvRawString(key string, target *string) {
	if val, ok := os.LookupEnv(key); ok {
		*target = val
	}
}

func overrideEnvInt(key string, target *int) error {
	val, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(val) == "" {
		return nil
	}
	parsed, err := strconv.Atoi(strings.TrimSpace(val))
	if err != nil {
		return fmt.Errorf("parse %s as int: %w", key, err)
	}
	*target = parsed
	return nil
}

func overrideEnvDuration(key string, target *time.Duration) error {
	val, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(val) == "" {
		return nil
	}
	parsed, err := time.ParseDuration(strings.TrimSpace(val))
	if err != nil {
		return fmt.Errorf("parse %s as duration: %w", key, err)
	}
	*target = parsed
	return nil
}

func overrideEnvBool(key string, target *bool) error {
	val, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(val) == "" {
		return nil
	}
	parsed, err := strconv.ParseBool(strings.TrimSpace(val))
	if err != nil {
		return fmt.Errorf("parse %s as bool: %w", key, err)
	}
	*target = parsed
	return nil
}

func overrideEnvStringSlice(key string, target *[]string) {
	val, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(val) == "" {
		return
	}
	*target = normalizeStringSlice(strings.Split(val, ","))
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
