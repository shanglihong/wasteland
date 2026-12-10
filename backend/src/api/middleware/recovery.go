package middleware

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"runtime/debug"
	"strings"
	"syscall"

	"github.com/gin-gonic/gin"
	"github.com/shanglihong/wasteland/backend/src/api"
	"github.com/shanglihong/wasteland/backend/src/common/apperr"
)

// Recovery 捕获应用方法与中间件链路中的未预期 panic，记录结构化日志并转换为标准 500 JSON 错误响应。
// 按 net/http 约定对 http.ErrAbortHandler 原样透传，对客户端断连仅记录告警而不尝试写响应。
func Recovery(logger *slog.Logger) gin.HandlerFunc {
	if logger == nil {
		logger = slog.Default()
	}

	return func(c *gin.Context) {
		defer func() {
			recovered := recover()
			if recovered == nil {
				return
			}

			if err, ok := recovered.(error); ok {
				if errors.Is(err, http.ErrAbortHandler) {
					panic(recovered)
				}
				if isBrokenPipeError(err) {
					logger.Warn("client disconnected during request handling",
						slog.String("method", requestMethod(c)),
						slog.String("path", requestPath(c)),
						slog.String("error", err.Error()),
					)
					c.Abort()
					return
				}
			}

			logger.Error("recovered from panic during http request",
				slog.String("method", requestMethod(c)),
				slog.String("path", requestPath(c)),
				slog.String("panic", fmt.Sprint(recovered)),
				slog.String("stack", string(debug.Stack())),
			)

			if !c.Writer.Written() {
				api.WriteError(c, apperr.Internal("服务内部错误，请稍后重试", nil))
			}
			c.Abort()
		}()

		c.Next()
	}
}

func isBrokenPipeError(err error) bool {
	var netErr *net.OpError
	if !errors.As(err, &netErr) {
		return false
	}
	var sysErr *os.SyscallError
	if !errors.As(netErr.Err, &sysErr) {
		return false
	}
	if errors.Is(sysErr.Err, syscall.EPIPE) || errors.Is(sysErr.Err, syscall.ECONNRESET) {
		return true
	}
	msg := strings.ToLower(sysErr.Error())
	return strings.Contains(msg, "broken pipe") || strings.Contains(msg, "connection reset by peer")
}

func requestMethod(c *gin.Context) string {
	if c == nil || c.Request == nil {
		return ""
	}
	return c.Request.Method
}

func requestPath(c *gin.Context) string {
	if c == nil || c.Request == nil || c.Request.URL == nil {
		return ""
	}
	return c.Request.URL.Path
}
