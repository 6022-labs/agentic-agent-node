package x402_test

import (
	"encoding/base64"
	"encoding/json"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/common/x402"
	"github.com/stretchr/testify/assert"
)

func TestWhenReadingSignInWithXChallenge(t *testing.T) {
	t.Parallel()

	challenge := &x402.SignInWithXChallenge{
		Info:            *siwxTestInfo(),
		SupportedChains: []x402.SignInWithXChain{{ChainId: "eip155:8453", Type: x402.SignInWithXTypeEip191}},
	}

	t.Run("Given a 402 that went over the wire with a challenge", func(t *testing.T) {
		t.Parallel()

		sent := &x402.PaymentRequired{X402Version: x402.Version}
		sent.SetSignInWithX(challenge)

		t.Run("Should read the challenge back", func(t *testing.T) {
			t.Parallel()

			header, err := x402.EncodeBase64Json(sent)
			assert.NoError(t, err)
			decoded, err := base64.StdEncoding.DecodeString(header)
			assert.NoError(t, err)
			var received x402.PaymentRequired
			assert.NoError(t, json.Unmarshal(decoded, &received))

			assert.Equal(t, challenge, received.SignInWithX())
		})
	})

	t.Run("Given a 402 without extensions", func(t *testing.T) {
		t.Parallel()

		t.Run("Should read no challenge", func(t *testing.T) {
			t.Parallel()

			paymentRequired := &x402.PaymentRequired{X402Version: x402.Version}

			assert.Nil(t, paymentRequired.SignInWithX())
		})
	})

	t.Run("Given a 402 whose challenge has the wrong shape", func(t *testing.T) {
		t.Parallel()

		t.Run("Should read no challenge", func(t *testing.T) {
			t.Parallel()

			paymentRequired := &x402.PaymentRequired{
				X402Version: x402.Version,
				Extensions:  map[string]any{x402.SignInWithXExtensionKey: "not an object"},
			}

			assert.Nil(t, paymentRequired.SignInWithX())
		})
	})
}
