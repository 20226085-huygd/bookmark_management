package handler

import (
	"bookmark-management/internal/dto"
	"bookmark-management/internal/service/mocks"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestHealthHandler_CheckHealth(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	type errResp struct {
		Error string `json:"error"`
	}

	testCases := []struct {
		name string

		setupRequest func(ctx *gin.Context)
		setupMockSvc func(t *testing.T) *mocks.HealthService

		expectedStatus int
		expectedBody   any
	}{
		{
			name: "success",

			setupRequest: func(ctx *gin.Context) {
				ctx.Request = httptest.NewRequest(http.MethodGet, "/health", nil)
			},
			setupMockSvc: func(t *testing.T) *mocks.HealthService {
				svcMock := mocks.NewHealthService(t)
				svcMock.On("CheckHealth").Return(dto.Info{
					ServiceName: "bookmark-management",
					InstanceID:  "instance-123",
				}, nil)
				return svcMock
			},

			expectedStatus: http.StatusOK,
			expectedBody: dto.HealthCheckResponse{
				Message: "healthy",
				Data: dto.Info{
					ServiceName: "bookmark-management",
					InstanceID:  "instance-123",
				},
			},
		},
		{
			name: "service error",

			setupRequest: func(ctx *gin.Context) {
				ctx.Request = httptest.NewRequest(http.MethodGet, "/health", nil)
			},
			setupMockSvc: func(t *testing.T) *mocks.HealthService {
				svcMock := mocks.NewHealthService(t)
				svcMock.On("CheckHealth").Return(dto.Info{}, errors.New("dependency unavailable"))
				return svcMock
			},

			expectedStatus: http.StatusInternalServerError,
			expectedBody:   errResp{Error: "dependency unavailable"},
		},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			rec := httptest.NewRecorder()
			gc, _ := gin.CreateTestContext(rec)
			tc.setupRequest(gc)

			mockSvc := tc.setupMockSvc(t)
			testHandler := NewHealthHandler(mockSvc)

			testHandler.CheckHealth(gc)

			assert.Equal(t, tc.expectedStatus, rec.Code)

			expectedBytes, err := json.Marshal(tc.expectedBody)
			assert.NoError(t, err)

			assert.JSONEq(t, string(expectedBytes), rec.Body.String())
		})
	}
}
