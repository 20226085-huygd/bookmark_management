package endpoint

import (
	"bookmark-management/internal/api"
	"bookmark-management/internal/dto"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestHealthEndpoint(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	testCases := []struct {
		name string

		setupTestHTTP func(app api.Engine) *httptest.ResponseRecorder

		expectedStatus int
		expectedMsg    string
	}{
		{
			name: "success",

			setupTestHTTP: func(app api.Engine) *httptest.ResponseRecorder {
				req := httptest.NewRequest(http.MethodGet, "/api/v0/health", nil)
				rec := httptest.NewRecorder()
				app.ServeHttp(rec, req)
				return rec
			},

			expectedStatus: http.StatusOK,
			expectedMsg:    "healthy",
		},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cfg := &api.Config{
				Port:        "8000",
				ServiceName: "bookmark-management",
				InstanceID:  "test-instance",
			}
			app := api.InitializeAPI(cfg)

			rec := tc.setupTestHTTP(app)

			assert.Equal(t, tc.expectedStatus, rec.Code)

			var got dto.HealthCheckResponse
			err := json.Unmarshal(rec.Body.Bytes(), &got)
			assert.NoError(t, err)

			assert.Equal(t, tc.expectedMsg, got.Message)
			assert.Equal(t, cfg.ServiceName, got.Data.ServiceName)
			assert.Equal(t, cfg.InstanceID, got.Data.InstanceID)
		})
	}
}
