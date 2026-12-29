package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_access/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/use_cases/responses"
	"github.com/6022-labs/agentic-agent-node/src/agent_knowledge_access/services"
	"github.com/6022-labs/agentic-agent-node/src/common/access"
	use_cases_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_access_mocks/use_cases_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenCheckingMemoryReadAccessTestingSuite struct {
	sut *services.MemoryAccessChecker

	mockCheckCallerPermission *use_cases_mocks.MockCheckCallerPermissionInterface
}

func WhenCheckingMemoryReadAccessBeforeEach(t *testing.T) *WhenCheckingMemoryReadAccessTestingSuite {
	mockController := gomock.NewController(t)

	mockCheckCallerPermission := use_cases_mocks.NewMockCheckCallerPermissionInterface(mockController)

	return &WhenCheckingMemoryReadAccessTestingSuite{
		sut: services.NewMemoryAccessChecker(mockCheckCallerPermission),

		mockCheckCallerPermission: mockCheckCallerPermission,
	}
}

func TestWhenCheckingMemoryReadAccess(t *testing.T) {
	t.Parallel()

	expected := &requests.CheckCallerPermissionRequest{
		CallerId: "caller",
		Scope:    access.ScopeMemory,
		Level:    access.LevelRead,
	}

	t.Run("Given the permission check fails", func(t *testing.T) {
		t.Parallel()

		checkErr := errors.New("db blew")

		initSuite := func(suite *WhenCheckingMemoryReadAccessTestingSuite) {
			suite.mockCheckCallerPermission.EXPECT().Execute(gomock.Any(), expected).Return(nil, checkErr)
		}

		t.Run("Should propagate the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenCheckingMemoryReadAccessBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.CanReadAll(context.Background(), "caller")

			assert.ErrorIs(t, err, checkErr)
		})
	})

	t.Run("Given the caller lacks the permission", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenCheckingMemoryReadAccessTestingSuite) {
			suite.mockCheckCallerPermission.EXPECT().
				Execute(gomock.Any(), expected).
				Return(&responses.CheckCallerPermissionResponse{Allowed: false}, nil)
		}

		t.Run("Should return false", func(t *testing.T) {
			t.Parallel()

			suite := WhenCheckingMemoryReadAccessBeforeEach(t)
			initSuite(suite)

			allowed, err := suite.sut.CanReadAll(context.Background(), "caller")

			assert.NoError(t, err)
			assert.False(t, allowed)
		})
	})

	t.Run("Given the caller has the permission", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenCheckingMemoryReadAccessTestingSuite) {
			suite.mockCheckCallerPermission.EXPECT().
				Execute(gomock.Any(), expected).
				Return(&responses.CheckCallerPermissionResponse{Allowed: true}, nil)
		}

		t.Run("Should return true", func(t *testing.T) {
			t.Parallel()

			suite := WhenCheckingMemoryReadAccessBeforeEach(t)
			initSuite(suite)

			allowed, err := suite.sut.CanReadAll(context.Background(), "caller")

			assert.NoError(t, err)
			assert.True(t, allowed)
		})
	})
}
