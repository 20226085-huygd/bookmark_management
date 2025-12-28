package service

import (
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
)

var urlSafeRegex = regexp.MustCompile(`^[A-Za-z0-9]`)

func TestPasswordService_GeneratePassword(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string

		expectedLen int
		expectErr   error
	}{
		{
			name:        "normal case",
			expectedLen: 10,
			expectErr:   nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			testSvc := NewPasswordService()

			password, err := testSvc.GeneratePassword()

			assert.Equal(t, tc.expectedLen, len(password))
			assert.Equal(t, tc.expectErr, err)
			assert.Equal(t, urlSafeRegex.MatchString(password), true)
		})
	}
}
