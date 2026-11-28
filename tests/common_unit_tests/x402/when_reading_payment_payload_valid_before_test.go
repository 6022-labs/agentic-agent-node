package x402_test

import (
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/common/x402"
	"github.com/stretchr/testify/assert"
)

func TestWhenReadingPaymentPayloadValidBefore(t *testing.T) {
	t.Parallel()

	t.Run("Given a Permit2 authorization", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return its deadline", func(t *testing.T) {
			t.Parallel()

			payload := &x402.PaymentPayload{Payload: x402.ExactEvmPayload{
				Permit2Authorization: &x402.Permit2Authorization{Nonce: "171", Deadline: "1800000000"},
			}}

			assert.Equal(t, "1800000000", payload.ValidBefore())
		})
	})

	t.Run("Given an EIP-3009 authorization", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return its validBefore", func(t *testing.T) {
			t.Parallel()

			payload := &x402.PaymentPayload{Payload: x402.ExactEvmPayload{
				Eip3009Authorization: &x402.Eip3009Authorization{Nonce: "0xab", ValidBefore: "1700000000"},
			}}

			assert.Equal(t, "1700000000", payload.ValidBefore())
		})
	})

	t.Run("Given no authorization", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return an empty string", func(t *testing.T) {
			t.Parallel()

			payload := &x402.PaymentPayload{}

			assert.Empty(t, payload.ValidBefore())
		})
	})
}
