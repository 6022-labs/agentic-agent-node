package use_cases_test

import (
	"context"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/common/access"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/use_cases"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/stretchr/testify/assert"
)

type WhenGettingMyAccessTestingSuite struct {
	sut *use_cases.GetMyAccess
}

func WhenGettingMyAccessBeforeEach(t *testing.T) *WhenGettingMyAccessTestingSuite {

	return &WhenGettingMyAccessTestingSuite{
		sut: use_cases.NewGetMyAccess(),
	}
}

func TestWhenGettingMyAccess(t *testing.T) {
	t.Parallel()

	t.Run("Given no caller id", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return Unauthorized without touching dependencies", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingMyAccessBeforeEach(t)

			_, err := suite.sut.Execute(context.Background())

			var appErr *apperrors.UnauthorizedError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "missing_caller_id", appErr.Code)
		})
	})

	t.Run("Given a caller with one permission", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return that permission only", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingMyAccessBeforeEach(t)

			response, err := suite.sut.Execute(common_tests.ContextWithPermission(access.ScopeLlm, access.LevelRead))

			assert.NoError(t, err)
			assert.Equal(t, access.Permissions{access.ScopeLlm: access.LevelRead}, response.Permissions)
			assert.True(t, response.Minted)
		})
	})
}
