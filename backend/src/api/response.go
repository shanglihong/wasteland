package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/shanglihong/wasteland/backend/src/common/apperr"
)

const defaultInternalErrorMessage = "服务内部错误，请稍后重试"

// WriteError 将应用层错误统一转换为协议约定的标准 JSON 错误响应，绝不向客户端泄露底层原因。
func WriteError(c *gin.Context, err error) {
	if appErr, ok := apperr.As(err); ok {
		status := appErr.HTTPStatus
		if status < 400 || status > 599 {
			status = http.StatusInternalServerError
		}
		code := appErr.Code
		if code == "" {
			code = apperr.CodeInternalError
		}
		message := appErr.Message
		if message == "" {
			message = defaultInternalErrorMessage
		}
		c.JSON(status, gin.H{
			"code":    code,
			"message": message,
		})
		return
	}

	c.JSON(http.StatusInternalServerError, gin.H{
		"code":    apperr.CodeInternalError,
		"message": defaultInternalErrorMessage,
	})
}
