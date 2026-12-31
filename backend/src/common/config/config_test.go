package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadFromEnvDefaults(t *testing.T) {
	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatalf("LoadFromEnv() unexpected error: %v", err)
	}

	if cfg.App.Addr() != "0.0.0.0:8080" || cfg.App.Mode != "debug" {
		t.Errorf("unexpected App defaults: addr=%q mode=%q", cfg.App.Addr(), cfg.App.Mode)
	}
	if cfg.MySQL.Host != "127.0.0.1" || cfg.MySQL.Port != 3306 || cfg.MySQL.Database != "wasteland" ||
		cfg.MySQL.ConnectTimeout != 5*time.Second || cfg.MySQL.ReadTimeout != 5*time.Second || cfg.MySQL.WriteTimeout != 5*time.Second {
		t.Errorf("unexpected MySQL defaults: %+v", cfg.MySQL)
	}
	if cfg.Redis.Addr() != "127.0.0.1:6379" || cfg.Redis.PoolSize != 20 {
		t.Errorf("unexpected Redis defaults: %+v", cfg.Redis)
	}
	if cfg.Auth.CookieName != "wasteland_session" || cfg.Auth.CookieSecure ||
		cfg.Auth.SessionTTL != 7*24*time.Hour || cfg.Auth.SessionKeyPrefix != "wasteland:auth:session:" ||
		cfg.Auth.Feishu.HTTPTimeout != 5*time.Second || len(cfg.Auth.Feishu.AllowedRedirectURIs) != 0 {
		t.Errorf("unexpected Auth defaults: %+v", cfg.Auth)
	}
	if cfg.User.SecretKey != "" ||
		cfg.WeRead.GatewayURL != "https://i.weread.qq.com/api/agent/gateway" ||
		cfg.WeRead.SkillVersion != "1.0.7" ||
		cfg.WeRead.HTTPTimeout != 5*time.Second {
		t.Errorf("unexpected User/WeRead defaults: user=%+v weread=%+v", cfg.User, cfg.WeRead)
	}
	if cfg.Scheduler.HTTPToken != "" {
		t.Errorf("unexpected Scheduler defaults: %+v", cfg.Scheduler)
	}
	if cfg.HotTopic.HTTPTimeout != 8*time.Second || cfg.HotTopic.MaxItemsPerCategory != 8 ||
		cfg.HotTopic.SnapshotTTL != 24*time.Hour || cfg.HotTopic.SourceCacheTTL != 6*time.Hour ||
		cfg.HotTopic.KeyPrefix != "wasteland:hot_topics:" {
		t.Errorf("unexpected HotTopic defaults: %+v", cfg.HotTopic)
	}
	if cfg.Reading.Rank.HTTPTimeout != 8*time.Second || cfg.Reading.Rank.MaxItemsPerCategory != 8 ||
		cfg.Reading.Rank.SnapshotTTL != 72*time.Hour || cfg.Reading.Rank.SourceCacheTTL != 24*time.Hour ||
		cfg.Reading.Rank.KeyPrefix != "wasteland:reading:ranks:" {
		t.Errorf("unexpected Reading.Rank defaults: %+v", cfg.Reading.Rank)
	}
	if cfg.Reading.Progress.MaxItems != 5 ||
		cfg.Reading.Progress.BookConcurrency != 3 || cfg.Reading.Progress.UserConcurrency != 2 {
		t.Errorf("unexpected Reading.Progress defaults: %+v", cfg.Reading.Progress)
	}
	if cfg.Reading.Shelf.MaxReadingBooks != 3 ||
		cfg.Reading.Shelf.MaxTags != 7 ||
		cfg.Reading.Shelf.WeReadCacheTTL != 5*time.Minute ||
		cfg.Reading.Shelf.WeReadCacheKeyPrefix != "wasteland:reading:weread_shelf:" {
		t.Errorf("unexpected Reading.Shelf defaults: %+v", cfg.Reading.Shelf)
	}
	if cfg.Reading.NoteSync.UserConcurrency != 2 ||
		cfg.Reading.NoteSync.BookConcurrency != 2 ||
		cfg.Reading.NoteSync.PerUserTimeout != 45*time.Second ||
		cfg.Reading.NoteSync.WeReadChapterCacheTTL != 7*24*time.Hour ||
		cfg.Reading.NoteSync.WeReadChapterCacheKeyPrefix != "wasteland:reading:weread_chapters:" {
		t.Errorf("unexpected Reading.NoteSync defaults: %+v", cfg.Reading.NoteSync)
	}
}

func TestLoadFromEnvOverrides(t *testing.T) {
	t.Setenv("APP_HOST", "127.0.0.1")
	t.Setenv("APP_PORT", "9090")
	t.Setenv("APP_MODE", "RELEASE")
	t.Setenv("APP_HEALTH_TIMEOUT", "5s")
	t.Setenv("MYSQL_HOST", "10.0.0.10")
	t.Setenv("MYSQL_PORT", "3307")
	t.Setenv("MYSQL_USER", "app_user")
	t.Setenv("MYSQL_PASSWORD", "p@ss/w:rd?1")
	t.Setenv("MYSQL_DATABASE", "wasteland_prod")
	t.Setenv("MYSQL_CONNECT_TIMEOUT", "8s")
	t.Setenv("MYSQL_LOG_LEVEL", "INFO")
	t.Setenv("REDIS_HOST", "10.0.0.11")
	t.Setenv("REDIS_PORT", "6380")
	t.Setenv("REDIS_DB", "2")
	t.Setenv("REDIS_POOL_SIZE", "30")
	t.Setenv("REDIS_MIN_IDLE_CONNS", "10")
	t.Setenv("AUTH_COOKIE_NAME", "custom_sid")
	t.Setenv("AUTH_COOKIE_SECURE", "true")
	t.Setenv("AUTH_SESSION_TTL", "24h")
	t.Setenv("AUTH_SESSION_KEY_PREFIX", "custom:session:")
	t.Setenv("AUTH_FEISHU_APP_ID", "cli_prod")
	t.Setenv("AUTH_FEISHU_APP_SECRET", "sec#prod")
	t.Setenv("AUTH_FEISHU_ALLOWED_REDIRECT_URIS", "https://example.com/api/auth/lark/callback, http://localhost:5173/api/auth/lark/callback")
	t.Setenv("AUTH_FEISHU_HTTP_TIMEOUT", "8s")
	t.Setenv("USER_SECRET_KEY", "user-secret-key-prod-0123456789ab")
	t.Setenv("WEREAD_GATEWAY_URL", "https://gateway.example.com/weread")
	t.Setenv("WEREAD_SKILL_VERSION", "1.1.0")
	t.Setenv("WEREAD_HTTP_TIMEOUT", "7s")
	t.Setenv("SCHEDULER_HTTP_TOKEN", "cron-secret-token-1234")
	t.Setenv("HOT_TOPIC_HTTP_TIMEOUT", "12s")
	t.Setenv("HOT_TOPIC_MAX_ITEMS_PER_CATEGORY", "10")
	t.Setenv("HOT_TOPIC_SNAPSHOT_TTL", "12h")
	t.Setenv("HOT_TOPIC_SOURCE_CACHE_TTL", "3h")
	t.Setenv("HOT_TOPIC_KEY_PREFIX", "custom:hot:")
	t.Setenv("READING_RANK_HTTP_TIMEOUT", "10s")
	t.Setenv("READING_RANK_MAX_ITEMS_PER_CATEGORY", "12")
	t.Setenv("READING_RANK_SNAPSHOT_TTL", "96h")
	t.Setenv("READING_RANK_SOURCE_CACHE_TTL", "48h")
	t.Setenv("READING_RANK_KEY_PREFIX", "custom:reading:ranks:")
	t.Setenv("READING_SHELF_MAX_READING_BOOKS", "5")
	t.Setenv("READING_SHELF_WEREAD_CACHE_TTL", "10m")
	t.Setenv("READING_SHELF_WEREAD_CACHE_KEY_PREFIX", "custom:reading:weread_shelf:")
	t.Setenv("READING_NOTE_SYNC_WEREAD_CHAPTER_CACHE_TTL", "72h")
	t.Setenv("READING_NOTE_SYNC_WEREAD_CHAPTER_CACHE_KEY_PREFIX", "custom:reading:weread_chapters:")

	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatalf("LoadFromEnv() unexpected error: %v", err)
	}

	if cfg.App.Addr() != "127.0.0.1:9090" {
		t.Errorf("App.Addr() = %q, want 127.0.0.1:9090", cfg.App.Addr())
	}
	if cfg.App.Mode != "release" {
		t.Errorf("App.Mode = %q, want release", cfg.App.Mode)
	}
	if cfg.App.HealthTimeout != 5*time.Second {
		t.Errorf("App.HealthTimeout = %v, want 5s", cfg.App.HealthTimeout)
	}
	if cfg.MySQL.Password != "p@ss/w:rd?1" {
		t.Errorf("MySQL.Password = %q, want p@ss/w:rd?1", cfg.MySQL.Password)
	}
	if cfg.MySQL.ConnectTimeout != 8*time.Second {
		t.Errorf("MySQL.ConnectTimeout = %v, want 8s", cfg.MySQL.ConnectTimeout)
	}
	if cfg.MySQL.LogLevel != "info" {
		t.Errorf("MySQL.LogLevel = %q, want info", cfg.MySQL.LogLevel)
	}
	if cfg.Redis.Addr() != "10.0.0.11:6380" || cfg.Redis.DB != 2 {
		t.Errorf("unexpected Redis overrides: %+v", cfg.Redis)
	}
	if cfg.Auth.CookieName != "custom_sid" || !cfg.Auth.CookieSecure || cfg.Auth.SessionTTL != 24*time.Hour ||
		cfg.Auth.SessionKeyPrefix != "custom:session:" || cfg.Auth.Feishu.AppID != "cli_prod" ||
		cfg.Auth.Feishu.AppSecret != "sec#prod" || cfg.Auth.Feishu.HTTPTimeout != 8*time.Second ||
		len(cfg.Auth.Feishu.AllowedRedirectURIs) != 2 {
		t.Errorf("unexpected Auth overrides: %+v", cfg.Auth)
	}
	if cfg.User.SecretKey != "user-secret-key-prod-0123456789ab" ||
		cfg.WeRead.GatewayURL != "https://gateway.example.com/weread" ||
		cfg.WeRead.SkillVersion != "1.1.0" ||
		cfg.WeRead.HTTPTimeout != 7*time.Second {
		t.Errorf("unexpected User/WeRead overrides: user=%+v weread=%+v", cfg.User, cfg.WeRead)
	}
	invalidUserCfg := DefaultConfig()
	invalidUserCfg.User.SecretKey = "invalid secret with space and enough len"
	if err := invalidUserCfg.Validate(); err == nil {
		t.Errorf("expected Validate() error when USER_SECRET_KEY contains whitespace")
	}
	if cfg.Scheduler.HTTPToken != "cron-secret-token-1234" {
		t.Errorf("unexpected Scheduler overrides: %+v", cfg.Scheduler)
	}
	if cfg.HotTopic.HTTPTimeout != 12*time.Second || cfg.HotTopic.MaxItemsPerCategory != 10 ||
		cfg.HotTopic.SnapshotTTL != 12*time.Hour || cfg.HotTopic.SourceCacheTTL != 3*time.Hour ||
		cfg.HotTopic.KeyPrefix != "custom:hot:" {
		t.Errorf("unexpected HotTopic overrides: %+v", cfg.HotTopic)
	}
	if cfg.Reading.Rank.HTTPTimeout != 10*time.Second || cfg.Reading.Rank.MaxItemsPerCategory != 12 ||
		cfg.Reading.Rank.SnapshotTTL != 96*time.Hour || cfg.Reading.Rank.SourceCacheTTL != 48*time.Hour ||
		cfg.Reading.Rank.KeyPrefix != "custom:reading:ranks:" {
		t.Errorf("unexpected Reading.Rank overrides: %+v", cfg.Reading.Rank)
	}
	if cfg.Reading.NoteSync.WeReadChapterCacheTTL != 72*time.Hour ||
		cfg.Reading.NoteSync.WeReadChapterCacheKeyPrefix != "custom:reading:weread_chapters:" {
		t.Errorf("unexpected Reading.NoteSync overrides: %+v", cfg.Reading.NoteSync)
	}
	if cfg.Reading.Shelf.MaxReadingBooks != 5 ||
		cfg.Reading.Shelf.WeReadCacheTTL != 10*time.Minute ||
		cfg.Reading.Shelf.WeReadCacheKeyPrefix != "custom:reading:weread_shelf:" {
		t.Errorf("unexpected Reading.Shelf overrides: %+v", cfg.Reading.Shelf)
	}
}

func TestLoadFromEnvValidationErrors(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
	}{
		{
			name: "invalid app port",
			env:  map[string]string{"APP_PORT": "70000"},
		},
		{
			name: "invalid app mode",
			env:  map[string]string{"APP_MODE": "staging"},
		},
		{
			name: "invalid mysql log level",
			env:  map[string]string{"MYSQL_LOG_LEVEL": "debug"},
		},
		{
			name: "mysql max open conns zero",
			env:  map[string]string{"MYSQL_MAX_OPEN_CONNS": "0"},
		},
		{
			name: "mysql idle greater than open",
			env: map[string]string{
				"MYSQL_MAX_IDLE_CONNS": "60",
				"MYSQL_MAX_OPEN_CONNS": "50",
			},
		},
		{
			name: "mysql connect timeout non-positive",
			env:  map[string]string{"MYSQL_CONNECT_TIMEOUT": "0s"},
		},
		{
			name: "mysql read timeout non-positive",
			env:  map[string]string{"MYSQL_READ_TIMEOUT": "0s"},
		},
		{
			name: "redis min idle greater than pool size",
			env: map[string]string{
				"REDIS_POOL_SIZE":      "5",
				"REDIS_MIN_IDLE_CONNS": "10",
			},
		},
		{
			name: "invalid duration format",
			env:  map[string]string{"REDIS_DIAL_TIMEOUT": "not-a-duration"},
		},
		{
			name: "invalid auth cookie name with separator",
			env:  map[string]string{"AUTH_COOKIE_NAME": "bad;cookie=name"},
		},
		{
			name: "invalid auth session ttl",
			env:  map[string]string{"AUTH_SESSION_TTL": "0s"},
		},
		{
			name: "invalid auth cookie secure bool",
			env:  map[string]string{"AUTH_COOKIE_SECURE": "maybe"},
		},
		{
			name: "invalid feishu authorize url non-https",
			env:  map[string]string{"AUTH_FEISHU_AUTHORIZE_URL": "http://passport.feishu.cn/authorize"},
		},
		{
			name: "invalid feishu authorize url scheme",
			env:  map[string]string{"AUTH_FEISHU_AUTHORIZE_URL": "ftp://passport.feishu.cn/authorize"},
		},
		{
			name: "invalid feishu token url",
			env:  map[string]string{"AUTH_FEISHU_TOKEN_URL": "ftp://passport.feishu.cn/token"},
		},
		{
			name: "invalid feishu redirect uri path",
			env:  map[string]string{"AUTH_FEISHU_ALLOWED_REDIRECT_URIS": "https://example.com/wrong/path"},
		},
		{
			name: "invalid feishu redirect uri with query",
			env:  map[string]string{"AUTH_FEISHU_ALLOWED_REDIRECT_URIS": "https://example.com/api/auth/lark/callback?foo=1"},
		},
		{
			name: "half configured feishu credentials",
			env:  map[string]string{"AUTH_FEISHU_APP_ID": "cli_only_id"},
		},
		{
			name: "feishu credentials without allowed redirect uris",
			env: map[string]string{
				"AUTH_FEISHU_APP_ID":     "cli_id",
				"AUTH_FEISHU_APP_SECRET": "sec_val",
			},
		},
		{
			name: "hot topic http timeout non-positive",
			env:  map[string]string{"HOT_TOPIC_HTTP_TIMEOUT": "0s"},
		},
		{
			name: "hot topic max items non-positive",
			env:  map[string]string{"HOT_TOPIC_MAX_ITEMS_PER_CATEGORY": "0"},
		},
		{
			name: "hot topic snapshot ttl non-positive",
			env:  map[string]string{"HOT_TOPIC_SNAPSHOT_TTL": "0s"},
		},
		{
			name: "hot topic source cache ttl non-positive",
			env:  map[string]string{"HOT_TOPIC_SOURCE_CACHE_TTL": "-1m"},
		},
		{
			name: "hot topic key prefix with whitespace",
			env:  map[string]string{"HOT_TOPIC_KEY_PREFIX": "bad prefix:"},
		},
		{
			name: "reading rank http timeout non-positive",
			env:  map[string]string{"READING_RANK_HTTP_TIMEOUT": "0s"},
		},
		{
			name: "reading rank max items non-positive",
			env:  map[string]string{"READING_RANK_MAX_ITEMS_PER_CATEGORY": "0"},
		},
		{
			name: "reading rank snapshot ttl non-positive",
			env:  map[string]string{"READING_RANK_SNAPSHOT_TTL": "0s"},
		},
		{
			name: "reading rank source cache ttl non-positive",
			env:  map[string]string{"READING_RANK_SOURCE_CACHE_TTL": "-1m"},
		},
		{
			name: "reading rank key prefix with whitespace",
			env:  map[string]string{"READING_RANK_KEY_PREFIX": "bad prefix:"},
		},
		{
			name: "invalid app trusted proxy",
			env:  map[string]string{"APP_TRUSTED_PROXIES": "127.0.0.1,not-an-ip"},
		},
		{
			name: "scheduler http token with whitespace",
			env:  map[string]string{"SCHEDULER_HTTP_TOKEN": "bad token"},
		},
		{
			name: "release mode requires cookie secure",
			env: map[string]string{
				"APP_MODE":           "release",
				"AUTH_COOKIE_SECURE": "false",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for k, v := range tc.env {
				t.Setenv(k, v)
			}
			if _, err := LoadFromEnv(); err == nil {
				t.Errorf("LoadFromEnv() expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestLoadWithYAMLFile(t *testing.T) {
	t.Run("missing default config.yaml falls back cleanly", func(t *testing.T) {
		origDir, err := os.Getwd()
		if err != nil {
			t.Fatalf("Getwd() failed: %v", err)
		}
		tmpDir := t.TempDir()
		if err := os.Chdir(tmpDir); err != nil {
			t.Fatalf("Chdir() failed: %v", err)
		}
		t.Cleanup(func() {
			_ = os.Chdir(origDir)
		})

		cfg, err := Load()
		if err != nil {
			t.Fatalf("Load() unexpected error when config.yaml missing: %v", err)
		}
		if cfg.App.Port != 8080 {
			t.Errorf("App.Port = %d, want 8080", cfg.App.Port)
		}
	})

	t.Run("default local files layer config.dev.yaml with config.local.yaml", func(t *testing.T) {
		origDir, err := os.Getwd()
		if err != nil {
			t.Fatalf("Getwd() failed: %v", err)
		}
		tmpDir := t.TempDir()
		if err := os.Chdir(tmpDir); err != nil {
			t.Fatalf("Chdir() failed: %v", err)
		}
		t.Cleanup(func() {
			_ = os.Chdir(origDir)
		})

		devYAML := "app:\n  port: 18082\nmysql:\n  user: dev_user\n  database: dev_db\n"
		localYAML := "mysql:\n  password: local_secret\nredis:\n  db: 4\n"
		if err := os.WriteFile(filepath.Join(tmpDir, "config.dev.yaml"), []byte(devYAML), 0o600); err != nil {
			t.Fatalf("WriteFile(config.dev.yaml) failed: %v", err)
		}
		if err := os.WriteFile(filepath.Join(tmpDir, "config.local.yaml"), []byte(localYAML), 0o600); err != nil {
			t.Fatalf("WriteFile(config.local.yaml) failed: %v", err)
		}

		cfg, err := Load()
		if err != nil {
			t.Fatalf("Load() unexpected error: %v", err)
		}
		if cfg.App.Port != 18082 || cfg.MySQL.User != "dev_user" || cfg.MySQL.Database != "dev_db" || cfg.MySQL.Password != "local_secret" || cfg.Redis.DB != 4 {
			t.Errorf("unexpected layered local config: app=%+v mysql=%+v redis=%+v", cfg.App, cfg.MySQL, cfg.Redis)
		}
	})

	t.Run("explicit yaml file merges with defaults and env overrides", func(t *testing.T) {
		tmpFile := filepath.Join(t.TempDir(), "config.yaml")
		content := `
app:
  host: 127.0.0.1
  port: 18080
  mode: RELEASE
  shutdown_timeout: 15s
auth:
  cookie_secure: true
scheduler:
  http_token: "yaml-release-token-16ch"
mysql:
  user: wasteland
  password: "p@ss#with$special%chars"
  database: wasteland_prod
redis:
  password: "redis#secret"
  db: 3
  dial_timeout: 7s
reading:
  rank:
    http_timeout: 9s
    max_items_per_category: 6
    snapshot_ttl: 48h
    source_cache_ttl: 12h
    key_prefix: "yaml:reading:ranks:"
`
		if err := os.WriteFile(tmpFile, []byte(content), 0o600); err != nil {
			t.Fatalf("WriteFile() failed: %v", err)
		}

		t.Setenv("APP_PORT", "19090")

		cfg, err := Load(tmpFile)
		if err != nil {
			t.Fatalf("Load(%q) unexpected error: %v", tmpFile, err)
		}
		if cfg.App.Host != "127.0.0.1" || cfg.App.Port != 19090 || cfg.App.Mode != "release" || cfg.App.ShutdownTimeout != 15*time.Second {
			t.Errorf("unexpected App config: %+v", cfg.App)
		}
		if cfg.App.HealthTimeout != 3*time.Second {
			t.Errorf("App.HealthTimeout = %v, want default 3s", cfg.App.HealthTimeout)
		}
		if cfg.MySQL.User != "wasteland" || cfg.MySQL.Password != "p@ss#with$special%chars" || cfg.MySQL.Database != "wasteland_prod" || cfg.MySQL.Port != 3306 {
			t.Errorf("unexpected MySQL config: %+v", cfg.MySQL)
		}
		if cfg.Redis.Password != "redis#secret" || cfg.Redis.DB != 3 || cfg.Redis.DialTimeout != 7*time.Second || cfg.Redis.PoolSize != 20 {
			t.Errorf("unexpected Redis config: %+v", cfg.Redis)
		}
		if cfg.Reading.Rank.HTTPTimeout != 9*time.Second || cfg.Reading.Rank.MaxItemsPerCategory != 6 ||
			cfg.Reading.Rank.SnapshotTTL != 48*time.Hour || cfg.Reading.Rank.SourceCacheTTL != 12*time.Hour ||
			cfg.Reading.Rank.KeyPrefix != "yaml:reading:ranks:" {
			t.Errorf("unexpected Reading.Rank config: %+v", cfg.Reading.Rank)
		}
	})

	t.Run("CONFIG_FILE env variable loads specified yaml file", func(t *testing.T) {
		tmpFile := filepath.Join(t.TempDir(), "prod.yaml")
		content := "app:\n  port: 18081\nmysql:\n  database: from_env_path\n"
		if err := os.WriteFile(tmpFile, []byte(content), 0o600); err != nil {
			t.Fatalf("WriteFile() failed: %v", err)
		}
		t.Setenv("CONFIG_FILE", tmpFile)

		cfg, err := Load()
		if err != nil {
			t.Fatalf("Load() with CONFIG_FILE unexpected error: %v", err)
		}
		if cfg.App.Port != 18081 || cfg.MySQL.Database != "from_env_path" {
			t.Errorf("unexpected config loaded via CONFIG_FILE: port=%d db=%q", cfg.App.Port, cfg.MySQL.Database)
		}
	})

	t.Run("missing explicit or CONFIG_FILE yaml returns error", func(t *testing.T) {
		nonexistent := filepath.Join(t.TempDir(), "nonexistent.yaml")
		if _, err := Load(nonexistent); err == nil {
			t.Fatal("Load(nonexistent) expected error, got nil")
		}
		t.Setenv("CONFIG_FILE", nonexistent)
		if _, err := Load(); err == nil {
			t.Fatal("Load() with nonexistent CONFIG_FILE expected error, got nil")
		}
	})

	t.Run("invalid yaml syntax returns error", func(t *testing.T) {
		tmpFile := filepath.Join(t.TempDir(), "broken.yaml")
		if err := os.WriteFile(tmpFile, []byte("app:\n  port: [broken"), 0o600); err != nil {
			t.Fatalf("WriteFile() failed: %v", err)
		}
		if _, err := Load(tmpFile); err == nil {
			t.Fatal("Load(broken.yaml) expected error, got nil")
		}
	})
}

func TestWeReadAndReadingProgressConfigValidate(t *testing.T) {
	t.Parallel()

	baseWeRead := DefaultConfig().WeRead
	if err := baseWeRead.Validate(); err != nil {
		t.Fatalf("default WeReadConfig.Validate() unexpected error: %v", err)
	}

	wereadCases := []struct {
		name   string
		mutate func(*WeReadConfig)
	}{
		{
			name: "invalid gateway url",
			mutate: func(c *WeReadConfig) {
				c.GatewayURL = "ftp://weread.qq.com/api"
			},
		},
		{
			name: "empty skill version",
			mutate: func(c *WeReadConfig) {
				c.SkillVersion = "   "
			},
		},
		{
			name: "skill version with whitespace",
			mutate: func(c *WeReadConfig) {
				c.SkillVersion = "1.0 6"
			},
		},
		{
			name: "non-positive timeout",
			mutate: func(c *WeReadConfig) {
				c.HTTPTimeout = 0
			},
		},
	}

	for _, tc := range wereadCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cfg := baseWeRead
			tc.mutate(&cfg)
			if err := cfg.Validate(); err == nil {
				t.Fatalf("Validate() expected error for %s, got nil", tc.name)
			}
		})
	}

	baseProgress := DefaultConfig().Reading.Progress
	if err := baseProgress.Validate(); err != nil {
		t.Fatalf("default ReadingProgressConfig.Validate() unexpected error: %v", err)
	}
	progressCases := []struct {
		name   string
		mutate func(*ReadingProgressConfig)
	}{
		{name: "max items <= 0", mutate: func(c *ReadingProgressConfig) { c.MaxItems = 0 }},
		{name: "book concurrency <= 0", mutate: func(c *ReadingProgressConfig) { c.BookConcurrency = 0 }},
		{name: "user concurrency <= 0", mutate: func(c *ReadingProgressConfig) { c.UserConcurrency = 0 }},
	}
	for _, tc := range progressCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cfg := baseProgress
			tc.mutate(&cfg)
			if err := cfg.Validate(); err == nil {
				t.Fatalf("ReadingProgressConfig.Validate() expected error for %s, got nil", tc.name)
			}
		})
	}

	baseShelf := DefaultConfig().Reading.Shelf
	if err := baseShelf.Validate(); err != nil {
		t.Fatalf("default ReadingShelfConfig.Validate() unexpected error: %v", err)
	}
	shelfCases := []struct {
		name   string
		mutate func(*ReadingShelfConfig)
	}{
		{name: "max reading books <= 0", mutate: func(c *ReadingShelfConfig) { c.MaxReadingBooks = 0 }},
		{name: "max tags <= 0", mutate: func(c *ReadingShelfConfig) { c.MaxTags = 0 }},
		{name: "max concepts per book <= 0", mutate: func(c *ReadingShelfConfig) { c.MaxConceptsPerBook = 0 }},
		{name: "weread cache ttl <= 0", mutate: func(c *ReadingShelfConfig) { c.WeReadCacheTTL = 0 }},
		{name: "weread cache key prefix empty", mutate: func(c *ReadingShelfConfig) { c.WeReadCacheKeyPrefix = "   " }},
		{name: "weread cache key prefix whitespace", mutate: func(c *ReadingShelfConfig) { c.WeReadCacheKeyPrefix = "bad prefix:" }},
	}
	for _, tc := range shelfCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cfg := baseShelf
			tc.mutate(&cfg)
			if err := cfg.Validate(); err == nil {
				t.Fatalf("ReadingShelfConfig.Validate() expected error for %s, got nil", tc.name)
			}
		})
	}
}
