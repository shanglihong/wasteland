package health

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	commonhealth "github.com/shanglihong/wasteland/backend/src/common/health"
)

type stubHealthService struct {
	report commonhealth.Report
}

func (s stubHealthService) CheckReadiness(context.Context) commonhealth.Report {
	return s.report
}

func newTestRouter(service stubHealthService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	NewHandler(service).RegisterRoutes(router)
	return router
}

func TestLivenessEndpoint(t *testing.T) {
	router := newTestRouter(stubHealthService{})

	req := httptest.NewRequest(http.MethodGet, "/health/live", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status code = %d, want 200", rec.Code)
	}

	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response failed: %v", err)
	}
	if body["status"] != commonhealth.StatusOK {
		t.Errorf("status = %q, want %q", body["status"], commonhealth.StatusOK)
	}
}

func TestReadinessEndpointHealthyAndUnhealthy(t *testing.T) {
	cases := []struct {
		name     string
		report   commonhealth.Report
		wantCode int
	}{
		{
			name: "all dependencies healthy",
			report: commonhealth.Report{
				Status: commonhealth.StatusOK,
				Dependencies: []commonhealth.DependencyStatus{
					{Name: "mysql", Status: commonhealth.StatusOK, Latency: "1ms"},
					{Name: "redis", Status: commonhealth.StatusOK, Latency: "500µs"},
				},
			},
			wantCode: http.StatusOK,
		},
		{
			name: "dependency down returns 503",
			report: commonhealth.Report{
				Status: commonhealth.StatusDown,
				Dependencies: []commonhealth.DependencyStatus{
					{Name: "mysql", Status: commonhealth.StatusOK, Latency: "1ms"},
					{Name: "redis", Status: commonhealth.StatusDown, Error: "unavailable", Latency: "2ms"},
				},
			},
			wantCode: http.StatusServiceUnavailable,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			router := newTestRouter(stubHealthService{report: tc.report})

			req := httptest.NewRequest(http.MethodGet, "/health/ready", nil)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("status code = %d, want %d", rec.Code, tc.wantCode)
			}

			var got commonhealth.Report
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("unmarshal response failed: %v", err)
			}
			if got.Status != tc.report.Status || len(got.Dependencies) != len(tc.report.Dependencies) {
				t.Errorf("response body = %+v, want %+v", got, tc.report)
			}
		})
	}
}
