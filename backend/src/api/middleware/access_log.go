package middleware

import (
	"context"
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

// AccessLog 使用结构化 slog 记录 HTTP 访问日志。
// 仅记录路由路径（URL.Path），严禁输出 RawQuery，防止 OAuth 回调中的 code / state 等敏感查询参数明文落入日志。
func AccessLog(logger *slog.Logger) gin.HandlerFunc {
	if logger == nil {
		logger = slog.Default()
	}

	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		ctx := context.Background()
		if c != nil && c.Request != nil {
			ctx = c.Request.Context()
		}

		logger.InfoContext(ctx, "http request",
			slog.String("method", requestMethod(c)),
			slog.String("path", requestPath(c)),
			slog.Int("status", c.Writer.Status()),
			slog.Duration("latency", time.Since(start)),
			slog.String("client_ip", c.ClientIP()),
		)
	}
}
