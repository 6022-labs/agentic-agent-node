package requests_test

import (
	"strings"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_access/use_cases/requests"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/stretchr/testify/assert"
)

func TestWhenValidatingGetCallerAccessRequest(t *testing.T) {
	t.Parallel()

	address := common_tests.RandomEthAddress().Hex()

	t.Run("Given neither an address nor an API key", func(t *testing.T) {
		t.Parallel()

		t.Run("Should reject it on the address field", func(t *testing.T) {
			t.Parallel()

			request := &requests.GetCallerAccessRequest{}

			err := request.ValidateAndSanitize()

			var appErr *apperrors.ValidationError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "address", appErr.Field)
		})
	})

	t.Run("Given both an address and an API key", func(t *testing.T) {
		t.Parallel()

		t.Run("Should reject it on the address field", func(t *testing.T) {
			t.Parallel()

			request := &requests.GetCallerAccessRequest{Address: address, ApiKey: "ank_key"}

			err := request.ValidateAndSanitize()

			var appErr *apperrors.ValidationError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "address", appErr.Field)
		})
	})

	t.Run("Given a malformed address", func(t *testing.T) {
		t.Parallel()

		t.Run("Should reject it on the address field", func(t *testing.T) {
			t.Parallel()

			request := &requests.GetCallerAccessRequest{Address: "0x123"}

			err := request.ValidateAndSanitize()

			var appErr *apperrors.ValidationError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "address", appErr.Field)
		})
	})

	t.Run("Given an address", func(t *testing.T) {
		t.Parallel()

		t.Run("Should lowercase it", func(t *testing.T) {
			t.Parallel()

			request := &requests.GetCallerAccessRequest{Address: address}

			assert.NoError(t, request.ValidateAndSanitize())
			assert.Equal(t, strings.ToLower(address), request.Address)
		})
	})

	t.Run("Given an API key", func(t *testing.T) {
		t.Parallel()

		t.Run("Should accept it", func(t *testing.T) {
			t.Parallel()

			request := &requests.GetCallerAccessRequest{ApiKey: "ank_key"}

			assert.NoError(t, request.ValidateAndSanitize())
		})
	})
}
