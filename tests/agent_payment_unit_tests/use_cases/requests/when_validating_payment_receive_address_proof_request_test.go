package requests_test

import (
	"strings"
	"testing"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_payment/use_cases/requests"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/stretchr/testify/assert"
)

func TestWhenValidatingPaymentReceiveAddressProofRequest(t *testing.T) {
	t.Parallel()

	t.Run("Given an empty nonce", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error on the addressProof.nonce field", func(t *testing.T) {
			t.Parallel()

			expiresAt := time.Now().Add(time.Minute)
			request := &requests.PaymentReceiveAddressProofRequest{Nonce: "  ", ExpiresAt: &expiresAt}

			err := request.ValidateAndSanitize()

			var validationError *apperrors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "addressProof.nonce", validationError.Field)
		})
	})

	t.Run("Given a nonce with a character outside [A-Za-z0-9:_-]", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error on the addressProof.nonce field", func(t *testing.T) {
			t.Parallel()

			expiresAt := time.Now().Add(time.Minute)
			request := &requests.PaymentReceiveAddressProofRequest{Nonce: "proof:0123 4567", ExpiresAt: &expiresAt}

			err := request.ValidateAndSanitize()

			var validationError *apperrors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "addressProof.nonce", validationError.Field)
		})
	})

	t.Run("Given a nonce longer than 78 characters", func(t *testing.T) {
		t.Parallel()

		// payment_receive_nonces.nonce holds 78 characters.
		t.Run("Should return a validation error on the addressProof.nonce field", func(t *testing.T) {
			t.Parallel()

			expiresAt := time.Now().Add(time.Minute)
			request := &requests.PaymentReceiveAddressProofRequest{
				Nonce:     strings.Repeat("a", 79),
				ExpiresAt: &expiresAt,
			}

			err := request.ValidateAndSanitize()

			var validationError *apperrors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "addressProof.nonce", validationError.Field)
		})
	})

	t.Run("Given no expiry", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error on the addressProof.expiresAt field", func(t *testing.T) {
			t.Parallel()

			request := &requests.PaymentReceiveAddressProofRequest{Nonce: "proof:0123456789abcdef"}

			err := request.ValidateAndSanitize()

			var validationError *apperrors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "addressProof.expiresAt", validationError.Field)
		})
	})

	t.Run("Given a padded 78-character nonce and an expiry", func(t *testing.T) {
		t.Parallel()

		t.Run("Should trim the nonce", func(t *testing.T) {
			t.Parallel()

			expiresAt := time.Now().Add(time.Minute)
			nonce := "proof:" + strings.Repeat("a", 72)
			request := &requests.PaymentReceiveAddressProofRequest{Nonce: " " + nonce + " ", ExpiresAt: &expiresAt}

			assert.NoError(t, request.ValidateAndSanitize())
			assert.Equal(t, nonce, request.Nonce)
		})
	})
}
