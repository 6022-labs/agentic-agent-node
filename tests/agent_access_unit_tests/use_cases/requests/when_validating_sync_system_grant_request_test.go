package requests_test

import (
	"strings"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_access/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/use_cases/requests"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/stretchr/testify/assert"
)

func TestWhenValidatingSyncSystemGrantRequest(t *testing.T) {
	t.Parallel()

	address := common_tests.RandomEthAddress().Hex()

	t.Run("Given a role that is not a system one", func(t *testing.T) {
		t.Parallel()

		t.Run("Should reject it on the role field", func(t *testing.T) {
			t.Parallel()

			request := &requests.SyncSystemGrantRequest{Role: enums.AccessGrantRoleMember, Address: address}

			err := request.ValidateAndSanitize()

			var appErr *apperrors.ValidationError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "role", appErr.Field)
		})
	})

	t.Run("Given a malformed address", func(t *testing.T) {
		t.Parallel()

		t.Run("Should reject it on the address field", func(t *testing.T) {
			t.Parallel()

			request := &requests.SyncSystemGrantRequest{Role: enums.AccessGrantRoleAgent, Address: "0x123"}

			err := request.ValidateAndSanitize()

			var appErr *apperrors.ValidationError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "address", appErr.Field)
		})
	})

	t.Run("Given a system role", func(t *testing.T) {
		t.Parallel()

		t.Run("Should lowercase the address", func(t *testing.T) {
			t.Parallel()

			request := &requests.SyncSystemGrantRequest{Role: enums.AccessGrantRoleAgent, Address: address}

			assert.NoError(t, request.ValidateAndSanitize())
			assert.Equal(t, strings.ToLower(address), request.Address)
		})
	})
}
