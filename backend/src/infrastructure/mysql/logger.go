package mysql

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

const defaultSlowSQLThreshold = 200 * time.Millisecond

// gormSlogLogger 将 GORM 的 SQL 错误、慢查询与调试日志统一桥接到标准 slog，
// 自动继承开发环境彩色高亮与生产环境单行纯净 JSON 规范。
type gormSlogLogger struct {
	level         gormlogger.LogLevel
	slowThreshold time.Duration
}

func newGormSlogLogger(level gormlogger.LogLevel) gormlogger.Interface {
	return &gormSlogLogger{
		level:         level,
		slowThreshold: defaultSlowSQLThreshold,
	}
}

func (l *gormSlogLogger) LogMode(level gormlogger.LogLevel) gormlogger.Interface {
	copied := *l
	copied.level = level
	return &copied
}

func (l *gormSlogLogger) Info(ctx context.Context, msg string, data ...any) {
	if l.level >= gormlogger.Info {
		slog.Default().InfoContext(ctx, "mysql", slog.String("detail", fmt.Sprintf(msg, data...)))
	}
}

func (l *gormSlogLogger) Warn(ctx context.Context, msg string, data ...any) {
	if l.level >= gormlogger.Warn {
		slog.Default().WarnContext(ctx, "mysql", slog.String("detail", fmt.Sprintf(msg, data...)))
	}
}

func (l *gormSlogLogger) Error(ctx context.Context, msg string, data ...any) {
	if l.level >= gormlogger.Error {
		slog.Default().ErrorContext(ctx, "mysql", slog.String("detail", fmt.Sprintf(msg, data...)))
	}
}

func (l *gormSlogLogger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	if l.level <= gormlogger.Silent {
		return
	}

	elapsed := time.Since(begin)
	sqlText, rows := fc()
	logger := slog.Default()

	switch {
	case err != nil && l.level >= gormlogger.Error && !errors.Is(err, gorm.ErrRecordNotFound):
		logger.ErrorContext(ctx, "mysql query error",
			slog.Int64("duration_ms", elapsed.Milliseconds()),
			slog.Int64("rows", rows),
			slog.String("sql", sqlText),
			slog.String("error", err.Error()),
		)
	case l.slowThreshold > 0 && elapsed > l.slowThreshold && l.level >= gormlogger.Warn:
		logger.WarnContext(ctx, "mysql slow query",
			slog.Int64("duration_ms", elapsed.Milliseconds()),
			slog.Int64("rows", rows),
			slog.String("sql", sqlText),
		)
	case l.level >= gormlogger.Info:
		logger.InfoContext(ctx, "mysql query",
			slog.Int64("duration_ms", elapsed.Milliseconds()),
			slog.Int64("rows", rows),
			slog.String("sql", sqlText),
		)
	}
}
