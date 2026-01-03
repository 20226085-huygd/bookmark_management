package service

import (
	"bookmark-management/internal/dto"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHealthService_CheckHealth(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string

		setupSvc func() HealthService

		expectedInfo dto.Info
		expectErr    error
	}{
		{
			name: "empty values",

			setupSvc: func() HealthService {
				return NewHealthService("", "")
			},

			expectedInfo: dto.Info{
				ServiceName: "",
				InstanceID:  "",
			},
			expectErr: nil,
		},
		{
			name: "returns configured service info",

			setupSvc: func() HealthService {
				return NewHealthService("bookmark-management", "instance-123")
			},

			expectedInfo: dto.Info{
				ServiceName: "bookmark-management",
				InstanceID:  "instance-123",
			},
			expectErr: nil,
		},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			testSvc := tc.setupSvc()

			info, err := testSvc.CheckHealth()

			assert.Equal(t, tc.expectedInfo, info)
			assert.Equal(t, tc.expectErr, err)
		})
	}
}
