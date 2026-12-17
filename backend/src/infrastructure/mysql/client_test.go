package mysql

import (
	"context"
	"strings"
	"testing"
	"time"

	mysqldriver "github.com/go-sql-driver/mysql"
	"github.com/shanglihong/wasteland/backend/src/common/config"
	gormlogger "gorm.io/gorm/logger"
)

func TestBuildDSNHandlesSpecialCharacters(t *testing.T) {
	cfg := config.MySQLConfig{
		Host:           "127.0.0.1",
		Port:           3306,
		User:           "wasteland",
		Password:       "p@ss/w:rd?1&2#3",
		Database:       "wasteland_db",
		ConnectTimeout: 5 * time.Second,
		ReadTimeout:    4 * time.Second,
		WriteTimeout:   6 * time.Second,
	}

	dsn := BuildDSN(cfg)
	parsed, err := mysqldriver.ParseDSN(dsn)
	if err != nil {
		t.Fatalf("ParseDSN() failed for generated DSN %q: %v", dsn, err)
	}

	if parsed.User != cfg.User {
		t.Errorf("User = %q, want %q", parsed.User, cfg.User)
	}
	if parsed.Passwd != cfg.Password {
		t.Errorf("Passwd = %q, want %q", parsed.Passwd, cfg.Password)
	}
	if parsed.Addr != "127.0.0.1:3306" {
		t.Errorf("Addr = %q, want 127.0.0.1:3306", parsed.Addr)
	}
	if parsed.DBName != cfg.Database {
		t.Errorf("DBName = %q, want %q", parsed.DBName, cfg.Database)
	}
	if !parsed.ParseTime {
		t.Errorf("ParseTime = false, want true")
	}
	if parsed.Loc != time.UTC || strings.Contains(dsn, "loc=Local") {
		t.Errorf("Loc = %v (dsn=%q), want UTC", parsed.Loc, dsn)
	}
	if parsed.Collation != "utf8mb4_unicode_ci" {
		t.Errorf("Collation = %q, want utf8mb4_unicode_ci", parsed.Collation)
	}
	if parsed.ReadTimeout != 4*time.Second || parsed.WriteTimeout != 6*time.Second {
		t.Errorf("ReadTimeout=%v WriteTimeout=%v, want 4s / 6s", parsed.ReadTimeout, parsed.WriteTimeout)
	}
}

func TestParseLogLevel(t *testing.T) {
	cases := map[string]gormlogger.LogLevel{
		"silent": gormlogger.Silent,
		"error":  gormlogger.Error,
		"warn":   gormlogger.Warn,
		"info":   gormlogger.Info,
		"INFO":   gormlogger.Info,
	}

	for input, want := range cases {
		got, err := parseLogLevel(input)
		if err != nil {
			t.Errorf("parseLogLevel(%q) unexpected error: %v", input, err)
		}
		if got != want {
			t.Errorf("parseLogLevel(%q) = %v, want %v", input, got, want)
		}
	}

	if _, err := parseLogLevel("invalid"); err == nil {
		t.Error("parseLogLevel(invalid) expected error, got nil")
	}
}

func TestNilClientSafety(t *testing.T) {
	var c *Client
	if c.Name() != "mysql" {
		t.Errorf("Name() = %q, want mysql", c.Name())
	}
	if c.DB() != nil {
		t.Error("DB() expected nil on nil client")
	}
	if err := c.Ping(context.Background()); err == nil {
		t.Error("Ping() expected error on nil client, got nil")
	}
	if err := c.Close(); err != nil {
		t.Errorf("Close() unexpected error on nil client: %v", err)
	}
}

func TestNewClientInvalidConfig(t *testing.T) {
	_, err := NewClient(context.Background(), config.MySQLConfig{})
	if err == nil {
		t.Error("NewClient() expected validation error on empty config, got nil")
	}
}
