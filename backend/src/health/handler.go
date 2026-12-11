package health

import (
	"net/http"

	"github.com/gin-gonic/gin"
	apphealth "github.com/shanglihong/wasteland/backend/src/application/health"
	commonhealth "github.com/shanglihong/wasteland/backend/src/common/health"
)

const (
	// LivePath 进程存活探针路径。
	LivePath = "/health/live"
	// ReadyPath 依赖就绪探针路径。
	ReadyPath = "/health/ready"
)

// Handler 提供 Liveness 与 Readiness HTTP 探针，仅依赖应用层健康检查服务。
type Handler struct {
	service apphealth.Service
}

// NewHandler 创建健康探针处理器。
func NewHandler(service apphealth.Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes 向 Gin 路由器注册存活与就绪探针路由。
func (h *Handler) RegisterRoutes(router gin.IRoutes) {
	router.GET(LivePath, h.Liveness)
	router.GET(ReadyPath, h.Readiness)
}

// Liveness 返回进程存活状态，不访问外部依赖。
func (h *Handler) Liveness(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": commonhealth.StatusOK,
	})
}

// Readiness 通过应用层服务检查所有依赖的就绪状态。
func (h *Handler) Readiness(c *gin.Context) {
	if h == nil || h.service == nil {
		c.JSON(http.StatusServiceUnavailable, commonhealth.Report{
			Status: commonhealth.StatusDown,
		})
		return
	}

	report := h.service.CheckReadiness(c.Request.Context())
	statusCode := http.StatusOK
	if !report.Healthy() {
		statusCode = http.StatusServiceUnavailable
	}
	c.JSON(statusCode, report)
}
