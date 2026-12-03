package requests_test

import (
	"strings"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_payment/use_cases/requests"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/stretchr/testify/assert"
)

func TestWhenValidatingGetPaymentTokenRequest(t *testing.T) {
	t.Parallel()

	generateGetPaymentTokenRequest := func() *requests.GetPaymentTokenRequest {
		return &requests.GetPaymentTokenRequest{
			Network: "eip155:80002",
			Asset:   common_tests.RandomEthAddress().Hex(),
		}
	}

	t.Run("Given a network that is not CAIP-2", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error on the network field", func(t *testing.T) {
			t.Parallel()

			request := generateGetPaymentTokenRequest()
			request.Network = "base"

			var validationErr *apperrors.ValidationError
			assert.ErrorAs(t, request.ValidateAndSanitize(), &validationErr)
			assert.Equal(t, "network", validationErr.Field)
		})
	})

	t.Run("Given an asset that is not an address", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error on the asset field", func(t *testing.T) {
			t.Parallel()

			request := generateGetPaymentTokenRequest()
			request.Asset = "0x1234"

			var validationErr *apperrors.ValidationError
			assert.ErrorAs(t, request.ValidateAndSanitize(), &validationErr)
			assert.Equal(t, "asset", validationErr.Field)
		})
	})

	t.Run("Given a checksummed asset", func(t *testing.T) {
		t.Parallel()

		t.Run("Should store it lowercased", func(t *testing.T) {
			t.Parallel()

			request := generateGetPaymentTokenRequest()
			asset := request.Asset
			request.Asset = " " + asset + " "

			assert.NoError(t, request.ValidateAndSanitize())
			assert.Equal(t, strings.ToLower(asset), request.Asset)
		})
	})

	t.Run("Given a CAIP-2 network", func(t *testing.T) {
		t.Parallel()

		t.Run("Should expose its chain id", func(t *testing.T) {
			t.Parallel()

			request := generateGetPaymentTokenRequest()

			assert.NoError(t, request.ValidateAndSanitize())
			assert.Equal(t, "80002", request.ChainId())
		})
	})
}
