package requests_test

import (
	"strings"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_access/use_cases/requests"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/helpers"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/stretchr/testify/assert"
)

func TestWhenValidatingCheckCallerPermissionRequest(t *testing.T) {
	t.Parallel()

	t.Run("Given a blank caller id", func(t *testing.T) {
		t.Parallel()

		t.Run("Should reject it on the callerId field", func(t *testing.T) {
			t.Parallel()

			request := &requests.CheckCallerPermissionRequest{CallerId: "  "}

			err := request.ValidateAndSanitize()

			var appErr *apperrors.ValidationError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "callerId", appErr.Field)
		})
	})

	t.Run("Given a caller id over the length limit", func(t *testing.T) {
		t.Parallel()

		t.Run("Should reject it on the callerId field", func(t *testing.T) {
			t.Parallel()

			request := &requests.CheckCallerPermissionRequest{
				CallerId: strings.Repeat("a", helpers.CallerIdMaxLength+1),
			}

			err := request.ValidateAndSanitize()

			var appErr *apperrors.ValidationError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "callerId", appErr.Field)
		})
	})

	t.Run("Given a mixed-case caller id", func(t *testing.T) {
		t.Parallel()

		t.Run("Should lowercase it", func(t *testing.T) {
			t.Parallel()

			address := common_tests.RandomEthAddress().Hex()
			request := &requests.CheckCallerPermissionRequest{CallerId: address}

			assert.NoError(t, request.ValidateAndSanitize())
			assert.Equal(t, strings.ToLower(address), request.CallerId)
		})
	})
}
