package requests_test

import (
	"strings"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_payment/use_cases/requests"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/stretchr/testify/assert"
)

func TestWhenValidatingReleasePaymentReceiveNonceRequest(t *testing.T) {
	t.Parallel()

	t.Run("Given a payer that is not an address", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error on the payer field", func(t *testing.T) {
			t.Parallel()

			request := &requests.ReleasePaymentReceiveNonceRequest{Payer: "0xnope", Nonce: "171"}

			err := request.ValidateAndSanitize()

			var validationError *apperrors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "payer", validationError.Field)
		})
	})

	t.Run("Given a whitespace-only nonce", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error on the nonce field", func(t *testing.T) {
			t.Parallel()

			request := &requests.ReleasePaymentReceiveNonceRequest{
				Payer: common_tests.RandomEthAddress().Hex(),
				Nonce: "   ",
			}

			err := request.ValidateAndSanitize()

			var validationError *apperrors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "nonce", validationError.Field)
		})
	})

	t.Run("Given a padded checksummed payer and a padded nonce", func(t *testing.T) {
		t.Parallel()

		payer := common_tests.RandomEthAddress().Hex()

		// Nonces are stored under the lowercased payer, so a checksummed one must find them.
		t.Run("Should lowercase the payer and trim both", func(t *testing.T) {
			t.Parallel()

			request := &requests.ReleasePaymentReceiveNonceRequest{Payer: "  " + payer + "  ", Nonce: "  171  "}

			assert.NoError(t, request.ValidateAndSanitize())
			assert.Equal(t, strings.ToLower(payer), request.Payer)
			assert.Equal(t, "171", request.Nonce)
		})
	})
}
