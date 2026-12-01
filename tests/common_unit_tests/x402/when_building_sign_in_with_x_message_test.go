package x402_test

import (
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/common/x402"
	"github.com/stretchr/testify/assert"
)

const siwxTestAddress = "0x70997970C51812dc3A010C7d01b50e0d17dc79C8"

func siwxTestInfo() *x402.SignInWithXInfo {
	return &x402.SignInWithXInfo{
		Domain:         "agent.example.com",
		Uri:            "https://agent.example.com/api/a2a",
		Version:        "1",
		Nonce:          "0123456789abcdef0123456789abcdef",
		IssuedAt:       "2026-11-30T10:00:00Z",
		ExpirationTime: "2026-11-30T10:05:00Z",
		Statement:      "Sign in to call this agent",
	}
}

func TestWhenBuildingSignInWithXMessage(t *testing.T) {
	t.Parallel()

	t.Run("Given a challenge with a statement and an expiration", func(t *testing.T) {
		t.Parallel()

		t.Run("Should render the EIP-4361 text", func(t *testing.T) {
			t.Parallel()

			message := x402.BuildSignInWithXMessage(siwxTestInfo(), siwxTestAddress, 8453)

			assert.Equal(t, "agent.example.com wants you to sign in with your Ethereum account:\n"+
				siwxTestAddress+"\n\n"+
				"Sign in to call this agent\n\n"+
				"URI: https://agent.example.com/api/a2a\n"+
				"Version: 1\n"+
				"Chain ID: 8453\n"+
				"Nonce: 0123456789abcdef0123456789abcdef\n"+
				"Issued At: 2026-11-30T10:00:00Z\n"+
				"Expiration Time: 2026-11-30T10:05:00Z", message)
		})
	})

	t.Run("Given a challenge without a statement", func(t *testing.T) {
		t.Parallel()

		info := siwxTestInfo()
		info.Statement = ""

		t.Run("Should omit the statement line", func(t *testing.T) {
			t.Parallel()

			message := x402.BuildSignInWithXMessage(info, siwxTestAddress, 8453)

			assert.Contains(t, message, siwxTestAddress+"\n\n\nURI: ")
		})
	})

	t.Run("Given a challenge with every optional field", func(t *testing.T) {
		t.Parallel()

		info := siwxTestInfo()
		info.NotBefore = "2026-11-30T10:01:00Z"
		info.RequestId = "request-1"
		info.Resources = []string{"https://a.example", "https://b.example"}

		t.Run("Should append them in EIP-4361 order", func(t *testing.T) {
			t.Parallel()

			message := x402.BuildSignInWithXMessage(info, siwxTestAddress, 8453)

			assert.Contains(t, message, "Expiration Time: 2026-11-30T10:05:00Z\n"+
				"Not Before: 2026-11-30T10:01:00Z\n"+
				"Request ID: request-1\n"+
				"Resources:\n- https://a.example\n- https://b.example")
		})
	})
}
