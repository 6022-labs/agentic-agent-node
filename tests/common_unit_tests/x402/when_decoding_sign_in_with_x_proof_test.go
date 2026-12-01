package x402_test

import (
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/common/x402"
	"github.com/stretchr/testify/assert"
)

func TestWhenDecodingSignInWithXProof(t *testing.T) {
	t.Parallel()

	t.Run("Given an encoded proof", func(t *testing.T) {
		t.Parallel()

		proof := &x402.SignInWithXProof{
			SignInWithXInfo: *siwxTestInfo(),
			Address:         siwxTestAddress,
			ChainId:         "eip155:8453",
			Type:            x402.SignInWithXTypeEip191,
			Signature:       "0xsignature",
		}

		t.Run("Should round-trip every field", func(t *testing.T) {
			t.Parallel()

			header, err := x402.EncodeBase64Json(proof)
			assert.NoError(t, err)

			decoded, err := x402.DecodeSignInWithXProof(header)

			assert.NoError(t, err)
			assert.Equal(t, proof, decoded)
		})
	})

	t.Run("Given a header that is not base64", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return an error", func(t *testing.T) {
			t.Parallel()

			decoded, err := x402.DecodeSignInWithXProof("not base64!")

			assert.Nil(t, decoded)
			assert.ErrorContains(t, err, "base64")
		})
	})

	t.Run("Given a header that is not JSON", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return an error", func(t *testing.T) {
			t.Parallel()

			decoded, err := x402.DecodeSignInWithXProof("bm90IGpzb24=")

			assert.Nil(t, decoded)
			assert.ErrorContains(t, err, "JSON")
		})
	})
}
