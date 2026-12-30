package middleware

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shanglihong/wasteland/backend/src/utils"
)

type responseCaptureWriter struct {
	gin.ResponseWriter
	limit int
	buf   bytes.Buffer
}

func (w *responseCaptureWriter) Write(p []byte) (int, error) {
	w.capture(p)
	return w.ResponseWriter.Write(p)
}

func (w *responseCaptureWriter) WriteString(s string) (int, error) {
	w.capture([]byte(s))
	return w.ResponseWriter.WriteString(s)
}

func (w *responseCaptureWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func (w *responseCaptureWriter) capture(p []byte) {
	// 仅在异常状态码（>= 400）时捕获响应体，正常 2xx/3xx 响应零拷贝、零内存分配。
	if w.Status() < 400 || len(p) == 0 || w.buf.Len() >= w.limit {
		return
	}
	remain := w.limit - w.buf.Len()
	if len(p) > remain {
		p = p[:remain]
	}
	_, _ = w.buf.Write(p)
}

// AccessLog 使用结构化 slog 记录入站 HTTP 请求与异常响应日志（direction="inbound"）。
// 仅记录路由路径（URL.Path），严禁输出 RawQuery，并对敏感请求头与 JSON 敏感字段自动脱敏。
func AccessLog(logger *slog.Logger) gin.HandlerFunc {
	if logger == nil {
		logger = slog.Default()
	}

	return func(c *gin.Context) {
		start := time.Now()
		isWS := c != nil && strings.EqualFold(c.GetHeader("Upgrade"), "websocket")

		var (
			reqLog  utils.HTTPRequestLog
			capture *responseCaptureWriter
		)
		if c != nil && c.Request != nil {
			var reqBody []byte
			if !isWS {
				reqBody = utils.PeekRequestBody(c.Request, utils.MaxHTTPLogBodyBytes+1)
				capture = &responseCaptureWriter{
					ResponseWriter: c.Writer,
					limit:          utils.MaxHTTPLogBodyBytes + 1,
				}
				c.Writer = capture
			}
			reqLog = utils.BuildHTTPRequestLog(c.Request, reqBody, false)
			reqLog.Headers = nil
		}

		c.Next()

		ctx := context.Background()
		if c != nil && c.Request != nil {
			ctx = c.Request.Context()
		}

		status := c.Writer.Status()
		attrs := []slog.Attr{
			slog.String("direction", "inbound"),
			slog.String("method", requestMethod(c)),
			slog.String("path", requestPath(c)),
			slog.Int("status", status),
			slog.Int64("duration_ms", time.Since(start).Milliseconds()),
			slog.String("client_ip", c.ClientIP()),
		}
		if len(reqLog.Body) > 0 || reqLog.RawBody != "" {
			attrs = append(attrs, slog.Any("request", reqLog))
		}

		msg := "inbound http request"
		level := slog.LevelInfo
		if status >= 400 {
			msg = "inbound http abnormal response"
			if status >= 500 {
				level = slog.LevelError
			} else {
				level = slog.LevelWarn
			}
			var respBytes []byte
			if capture != nil {
				respBytes = capture.buf.Bytes()
			}
			attrs = append(attrs, slog.Any("response", utils.BuildHTTPResponseLog(status, respBytes)))
		}

		logger.LogAttrs(ctx, level, msg, attrs...)
	}
}
