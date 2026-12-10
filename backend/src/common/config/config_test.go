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

func TestLoadWithEnvFile(t *testing.T) {
	t.Run("missing default env file falls back cleanly", func(t *testing.T) {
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
			t.Fatalf("Load() unexpected error when .env missing: %v", err)
		}
		if cfg.App.Port != 8080 {
			t.Errorf("App.Port = %d, want 8080", cfg.App.Port)
		}
	})

	t.Run("explicit env file loads values", func(t *testing.T) {
		tmpFile := filepath.Join(t.TempDir(), "test.env")
		content := "APP_PORT=18080\nMYSQL_DATABASE=env_file_db\n"
		if err := os.WriteFile(tmpFile, []byte(content), 0o600); err != nil {
			t.Fatalf("WriteFile() failed: %v", err)
		}

		t.Cleanup(func() {
			_ = os.Unsetenv("APP_PORT")
			_ = os.Unsetenv("MYSQL_DATABASE")
		})

		cfg, err := Load(tmpFile)
		if err != nil {
			t.Fatalf("Load(%q) unexpected error: %v", tmpFile, err)
		}
		if cfg.App.Port != 18080 || cfg.MySQL.Database != "env_file_db" {
			t.Errorf("unexpected loaded config: port=%d db=%q", cfg.App.Port, cfg.MySQL.Database)
		}
	})

	t.Run("missing explicit env file returns error", func(t *testing.T) {
		if _, err := Load(filepath.Join(t.TempDir(), "nonexistent.env")); err == nil {
			t.Fatal("Load(nonexistent) expected error, got nil")
		}
	})
}
