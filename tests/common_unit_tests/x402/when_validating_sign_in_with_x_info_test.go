package x402_test

import (
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/common/x402"
	"github.com/stretchr/testify/assert"
)

func TestWhenValidatingSignInWithXInfo(t *testing.T) {
	t.Parallel()

	generateInfo := func() *x402.SignInWithXInfo {
		return &x402.SignInWithXInfo{
			Domain:         "peer.example",
			Uri:            "https://peer.example/api/a2a",
			Version:        "1",
			Nonce:          "0123456789abcdef0123456789abcdef",
			IssuedAt:       "2026-11-30T10:00:00Z",
			ExpirationTime: "2026-11-30T10:05:00Z",
			Statement:      "Sign in to call this agent",
			Resources:      []string{"https://peer.example/api/a2a"},
		}
	}

	t.Run("Given a field holding a line break", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse it", func(t *testing.T) {
			t.Parallel()

			info := generateInfo()
			info.RequestId = "abc\nURI: https://bank.example"

			assert.ErrorContains(t, info.Validate(), "line break")
		})
	})

	t.Run("Given a version other than 1", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse it", func(t *testing.T) {
			t.Parallel()

			info := generateInfo()
			info.Version = "2"

			assert.ErrorContains(t, info.Validate(), "version")
		})
	})

	t.Run("Given a nonce with symbols", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse it", func(t *testing.T) {
			t.Parallel()

			info := generateInfo()
			info.Nonce = "abc-def-ghi"

			assert.ErrorContains(t, info.Validate(), "nonce")
		})
	})

	t.Run("Given too many resources", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse them", func(t *testing.T) {
			t.Parallel()

			info := generateInfo()
			for range 17 {
				info.Resources = append(info.Resources, "https://peer.example/r")
			}

			assert.ErrorContains(t, info.Validate(), "too long")
		})
	})

	t.Run("Given an issuedAt that is not RFC 3339", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse it", func(t *testing.T) {
			t.Parallel()

			info := generateInfo()
			info.IssuedAt = "yesterday"

			assert.ErrorContains(t, info.Validate(), "issuedAt")
		})
	})

	t.Run("Given no expirationTime", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse it", func(t *testing.T) {
			t.Parallel()

			info := generateInfo()
			info.ExpirationTime = ""

			assert.ErrorContains(t, info.Validate(), "expirationTime")
		})
	})

	t.Run("Given a validity longer than an hour", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse it", func(t *testing.T) {
			t.Parallel()

			info := generateInfo()
			info.ExpirationTime = "2026-12-30T10:00:00Z"

			assert.ErrorContains(t, info.Validate(), "longer than an hour")
		})
	})

	t.Run("Given a resource that is not an absolute URI", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse it", func(t *testing.T) {
			t.Parallel()

			info := generateInfo()
			info.Resources = []string{"/relative"}

			assert.ErrorContains(t, info.Validate(), "absolute URI")
		})
	})

	t.Run("Given plain EIP-4361 info", func(t *testing.T) {
		t.Parallel()

		t.Run("Should accept it", func(t *testing.T) {
			t.Parallel()

			assert.NoError(t, generateInfo().Validate())
		})
	})
}
