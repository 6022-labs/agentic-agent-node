package requests_test

import (
	"encoding/json"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_payment/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/requests"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/stretchr/testify/assert"
)

func validCreateResponsePaymentRequest() *requests.CreateResponsePaymentRequest {
	return &requests.CreateResponsePaymentRequest{
		Method:       enums.PaymentMethodX402,
		Payload:      json.RawMessage(`{"x402Version":2}`),
		Requirements: json.RawMessage(`{"network":"eip155:80002"}`),
	}
}

func TestWhenValidatingCreateResponsePaymentRequest(t *testing.T) {
	t.Parallel()

	t.Run("Given an unknown method", func(t *testing.T) {
		t.Parallel()
		req := validCreateResponsePaymentRequest()
		req.Method = "lightning"

		t.Run("Should reject on the payment.method field", func(t *testing.T) {
			t.Parallel()
			var validationErr *apperrors.ValidationError
			assert.ErrorAs(t, req.ValidateAndSanitize(), &validationErr)
			assert.Equal(t, "payment.method", validationErr.Field)
		})
	})

	t.Run("Given a method in another case", func(t *testing.T) {
		t.Parallel()
		req := validCreateResponsePaymentRequest()
		req.Method = " X402 "

		t.Run("Should normalize it", func(t *testing.T) {
			t.Parallel()
			assert.NoError(t, req.ValidateAndSanitize())
			assert.Equal(t, enums.PaymentMethodX402, req.Method)
		})
	})

	t.Run("Given no payload", func(t *testing.T) {
		t.Parallel()
		req := validCreateResponsePaymentRequest()
		req.Payload = nil

		t.Run("Should reject on the payment.payload field", func(t *testing.T) {
			t.Parallel()
			var validationErr *apperrors.ValidationError
			assert.ErrorAs(t, req.ValidateAndSanitize(), &validationErr)
			assert.Equal(t, "payment.payload", validationErr.Field)
		})
	})

	t.Run("Given no requirements", func(t *testing.T) {
		t.Parallel()
		req := validCreateResponsePaymentRequest()
		req.Requirements = nil

		t.Run("Should reject on the payment.requirements field", func(t *testing.T) {
			t.Parallel()
			var validationErr *apperrors.ValidationError
			assert.ErrorAs(t, req.ValidateAndSanitize(), &validationErr)
			assert.Equal(t, "payment.requirements", validationErr.Field)
		})
	})

	t.Run("Given a fully populated payment", func(t *testing.T) {
		t.Parallel()
		req := validCreateResponsePaymentRequest()

		t.Run("Should pass validation", func(t *testing.T) {
			t.Parallel()
			assert.NoError(t, req.ValidateAndSanitize())
		})
	})
}
