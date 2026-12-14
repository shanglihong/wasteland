package schedulers

import (
	"crypto/subtle"

	"github.com/gin-gonic/gin"
	"github.com/shanglihong/wasteland/backend/src/api"
	"github.com/shanglihong/wasteland/backend/src/common/apperr"
)

const (
	// PathPrefix 定时任务 HTTP 触发路由统一前缀。
	PathPrefix = "/schedulers"

	// TokenHeader 外部定时任务调用时携带的鉴权请求头名称。
	TokenHeader = "X-Scheduler-Token"
)

// TokenAuth 校验外部定时任务 HTTP 触发请求的共享密钥。
// token 为空时默认放行（适用于内网隔离或本地调试）；非空时使用常量时间比对 X-Scheduler-Token 请求头。
func TokenAuth(token string) gin.HandlerFunc {
	expected := []byte(token)
	return func(c *gin.Context) {
		if len(expected) == 0 {
			c.Next()
			return
		}
		provided := c.GetHeader(TokenHeader)
		if subtle.ConstantTimeCompare([]byte(provided), expected) != 1 {
			api.WriteError(c, apperr.Unauthorized(apperr.CodeAuthUnauthorized, "定时任务鉴权失败", nil))
			c.Abort()
			return
		}
		c.Next()
	}
}
