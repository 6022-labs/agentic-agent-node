package helpers_test

import (
	"context"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/common/access"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/helpers"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/stretchr/testify/assert"
)

func TestWhenRequiringPermission(t *testing.T) {
	t.Parallel()

	t.Run("Given no caller id", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return Forbidden with permission_denied", func(t *testing.T) {
			t.Parallel()

			err := helpers.RequirePermission(context.Background(), access.ScopeLlm, access.LevelRead)

			var appErr *apperrors.ForbiddenError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "permission_denied", appErr.Code)
		})
	})

	t.Run("Given the caller lacks the permission", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return Forbidden with permission_denied", func(t *testing.T) {
			t.Parallel()

			ctx := common_tests.ContextLackingPermission(access.ScopeLlm, access.LevelWrite)

			err := helpers.RequirePermission(ctx, access.ScopeLlm, access.LevelWrite)

			var appErr *apperrors.ForbiddenError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "permission_denied", appErr.Code)
		})
	})

	t.Run("Given the caller has the permission", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return nil", func(t *testing.T) {
			t.Parallel()

			ctx := common_tests.ContextWithPermission(access.ScopeLlm, access.LevelWrite)

			assert.NoError(t, helpers.RequirePermission(ctx, access.ScopeLlm, access.LevelRead))
		})
	})
}
