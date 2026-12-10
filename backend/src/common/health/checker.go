package health

import "context"

const (
	StatusOK   = "ok"
	StatusDown = "down"
)

// DependencyChecker 定义基础设施依赖的统一探活契约。
type DependencyChecker interface {
	Name() string
	Ping(ctx context.Context) error
}

// DependencyStatus 表示单个依赖项的就绪检查结果。
type DependencyStatus struct {
	Name    string `json:"name"`
	Status  string `json:"status"`
	Error   string `json:"error,omitempty"`
	Latency string `json:"latency"`
}

// Report 表示服务整体的就绪探针报告。
type Report struct {
	Status       string             `json:"status"`
	Dependencies []DependencyStatus `json:"dependencies"`
}

// Healthy 判断所有依赖是否均处于可用状态。
func (r Report) Healthy() bool {
	return r.Status == StatusOK
}
