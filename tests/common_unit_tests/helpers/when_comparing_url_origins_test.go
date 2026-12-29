package helpers_test

import (
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/common/helpers"
	"github.com/stretchr/testify/assert"
)

func TestWhenComparingUrlOrigins(t *testing.T) {
	t.Parallel()

	t.Run("Given the same server with another path", func(t *testing.T) {
		t.Parallel()

		t.Run("Should match", func(t *testing.T) {
			t.Parallel()

			assert.True(t, helpers.IsSameOrigin("https://mcp.example/a", "https://MCP.example/b"))
		})
	})

	t.Run("Given a default port written out", func(t *testing.T) {
		t.Parallel()

		t.Run("Should match", func(t *testing.T) {
			t.Parallel()

			assert.True(t, helpers.IsSameOrigin("https://mcp.example", "https://mcp.example:443"))
		})
	})

	t.Run("Given another host", func(t *testing.T) {
		t.Parallel()

		t.Run("Should not match", func(t *testing.T) {
			t.Parallel()

			assert.False(t, helpers.IsSameOrigin("https://mcp.example", "https://mcp.example.evil"))
		})
	})

	t.Run("Given another port", func(t *testing.T) {
		t.Parallel()

		t.Run("Should not match", func(t *testing.T) {
			t.Parallel()

			assert.False(t, helpers.IsSameOrigin("https://mcp.example", "https://mcp.example:8443"))
		})
	})

	t.Run("Given another scheme", func(t *testing.T) {
		t.Parallel()

		t.Run("Should not match", func(t *testing.T) {
			t.Parallel()

			assert.False(t, helpers.IsSameOrigin("https://mcp.example", "http://mcp.example"))
		})
	})

	t.Run("Given the host in the user info of another one", func(t *testing.T) {
		t.Parallel()

		t.Run("Should not match", func(t *testing.T) {
			t.Parallel()

			assert.False(t, helpers.IsSameOrigin("https://mcp.example", "https://mcp.example@evil.example"))
		})
	})

	t.Run("Given an url without a host", func(t *testing.T) {
		t.Parallel()

		t.Run("Should not match", func(t *testing.T) {
			t.Parallel()

			assert.False(t, helpers.IsSameOrigin("", ""))
		})
	})

	t.Run("Given a malformed url", func(t *testing.T) {
		t.Parallel()

		t.Run("Should not match", func(t *testing.T) {
			t.Parallel()

			assert.False(t, helpers.IsSameOrigin("https://mcp.example", "https://mcp.example:nope"))
		})
	})
}
