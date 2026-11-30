package requests_test

import (
	"strings"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_payment/use_cases/requests"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/stretchr/testify/assert"
)

func TestWhenValidatingSavePaymentReceiveRulePriceCollectionRequest(t *testing.T) {
	t.Parallel()

	t.Run("Given a network that is not CAIP-2", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a ValidationError on the network field", func(t *testing.T) {
			t.Parallel()

			request := &requests.SavePaymentReceiveRulePriceCollectionRequest{
				Network: "137",
				Address: common_tests.RandomEthAddress().Hex(),
			}

			err := request.ValidateAndSanitize("prices[0].collections[0]")

			var validationError *apperrors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "prices[0].collections[0].network", validationError.Field)
		})
	})

	t.Run("Given an address that is not hex", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a ValidationError on the address field", func(t *testing.T) {
			t.Parallel()

			request := &requests.SavePaymentReceiveRulePriceCollectionRequest{Network: "eip155:137", Address: "0xnope"}

			err := request.ValidateAndSanitize("prices[0].collections[0]")

			var validationError *apperrors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "prices[0].collections[0].address", validationError.Field)
		})
	})

	t.Run("Given a valid collection", func(t *testing.T) {
		t.Parallel()

		t.Run("Should canonicalize the network", func(t *testing.T) {
			t.Parallel()

			request := &requests.SavePaymentReceiveRulePriceCollectionRequest{
				Network: " eip155:137 ",
				Address: common_tests.RandomEthAddress().Hex(),
			}

			err := request.ValidateAndSanitize("prices[0].collections[0]")

			assert.NoError(t, err)
			assert.Equal(t, "eip155:137", request.Network)
		})

		t.Run("Should lowercase the address", func(t *testing.T) {
			t.Parallel()

			address := common_tests.RandomEthAddress().Hex()
			request := &requests.SavePaymentReceiveRulePriceCollectionRequest{Network: "eip155:137", Address: address}

			err := request.ValidateAndSanitize("prices[0].collections[0]")

			assert.NoError(t, err)
			assert.Equal(t, strings.ToLower(address), request.Address)
		})
	})
}
