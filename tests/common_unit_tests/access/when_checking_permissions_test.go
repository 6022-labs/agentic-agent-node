package access_test

import (
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/common/access"
	"github.com/stretchr/testify/assert"
)

func TestWhenCheckingPermissions(t *testing.T) {
	t.Parallel()

	t.Run("Given a closed scope", func(t *testing.T) {
		t.Parallel()

		t.Run("Should not allow reading it", func(t *testing.T) {
			t.Parallel()

			permissions := access.Permissions{access.ScopeLlm: access.LevelWrite}

			assert.False(t, permissions.Allows(access.ScopeTools, access.LevelRead))
		})
	})

	t.Run("Given a scope opened for reading", func(t *testing.T) {
		t.Parallel()

		t.Run("Should allow reading it", func(t *testing.T) {
			t.Parallel()

			permissions := access.Permissions{access.ScopeLlm: access.LevelRead}

			assert.True(t, permissions.Allows(access.ScopeLlm, access.LevelRead))
		})

		t.Run("Should not allow writing it", func(t *testing.T) {
			t.Parallel()

			permissions := access.Permissions{access.ScopeLlm: access.LevelRead}

			assert.False(t, permissions.Allows(access.ScopeLlm, access.LevelWrite))
		})
	})

	t.Run("Given a scope opened for writing", func(t *testing.T) {
		t.Parallel()

		t.Run("Should allow reading it", func(t *testing.T) {
			t.Parallel()

			permissions := access.Permissions{access.ScopeLlm: access.LevelWrite}

			assert.True(t, permissions.Allows(access.ScopeLlm, access.LevelRead))
		})

		t.Run("Should allow writing it", func(t *testing.T) {
			t.Parallel()

			permissions := access.Permissions{access.ScopeLlm: access.LevelWrite}

			assert.True(t, permissions.Allows(access.ScopeLlm, access.LevelWrite))
		})
	})
}
