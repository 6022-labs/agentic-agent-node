package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services"
	identity_interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_identity_mocks/services_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-agent-node/tests/agent_reasoning_mocks/repositories_mocks"
	"github.com/6022-labs/agentic-agent-node/tests/agent_reasoning_mocks/services_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/model_builders"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

type WhenReconcilingSelfToolsTestingSuite struct {
	sut *services.SelfToolReconciler

	mockSelfToolRegistry   *interfaces_mocks.MockSelfToolRegistryInterface
	mockSelfToolRepository *repositories_mocks.MockSelfToolRepositoryInterface
	mockAgentResolver      *identity_interfaces_mocks.MockAgentResolverInterface
}

func WhenReconcilingSelfToolsBeforeEach(t *testing.T) *WhenReconcilingSelfToolsTestingSuite {
	mockController := gomock.NewController(t)

	mockSelfToolRegistry := interfaces_mocks.NewMockSelfToolRegistryInterface(mockController)
	mockSelfToolRepository := repositories_mocks.NewMockSelfToolRepositoryInterface(mockController)
	mockAgentResolver := identity_interfaces_mocks.NewMockAgentResolverInterface(mockController)

	sut := services.NewSelfToolReconciler(
		zap.NewNop(),
		mockSelfToolRegistry,
		mockSelfToolRepository,
		mockAgentResolver,
	)

	return &WhenReconcilingSelfToolsTestingSuite{
		sut: sut,

		mockSelfToolRegistry:   mockSelfToolRegistry,
		mockSelfToolRepository: mockSelfToolRepository,
		mockAgentResolver:      mockAgentResolver,
	}
}

func TestWhenReconcilingSelfTools(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	agent := model_builders.NewAgentBuilder().Build()

	t.Run("Given the agent identity is not initialized", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenReconcilingSelfToolsTestingSuite) {
			suite.mockAgentResolver.EXPECT().Get(gomock.Any()).Return(nil, nil)
		}

		t.Run("Should fail without touching the repository", func(t *testing.T) {
			t.Parallel()

			suite := WhenReconcilingSelfToolsBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Reconcile(ctx)

			assert.ErrorContains(t, err, "not initialized")
		})
	})

	t.Run("Given listing the self tool names fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenReconcilingSelfToolsTestingSuite) {
			suite.mockAgentResolver.EXPECT().Get(gomock.Any()).Return(agent, nil)
			suite.mockSelfToolRegistry.EXPECT().ListDefaultEnabled().Return(map[string]bool{"get_identity": true})
			suite.mockSelfToolRepository.EXPECT().
				ListExistingNames(gomock.Any(), agent.Id, []string{"get_identity"}).
				Return(nil, errors.New("db down"))
		}

		t.Run("Should wrap the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenReconcilingSelfToolsBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Reconcile(ctx)

			assert.ErrorContains(t, err, "failed to list existing self tool names")
		})
	})

	t.Run("Given creating the missing rows fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenReconcilingSelfToolsTestingSuite) {
			suite.mockAgentResolver.EXPECT().Get(gomock.Any()).Return(agent, nil)
			suite.mockSelfToolRegistry.EXPECT().ListDefaultEnabled().Return(map[string]bool{"get_identity": true})
			suite.mockSelfToolRepository.EXPECT().
				ListExistingNames(gomock.Any(), agent.Id, []string{"get_identity"}).
				Return(nil, nil)
			suite.mockSelfToolRepository.EXPECT().
				CreateAll(gomock.Any(), gomock.Len(1)).
				Return(errors.New("db down"))
		}

		t.Run("Should wrap the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenReconcilingSelfToolsBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Reconcile(ctx)

			assert.ErrorContains(t, err, "failed to create self tool rows")
		})
	})

	t.Run("Given deleting the stale rows fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenReconcilingSelfToolsTestingSuite) {
			suite.mockAgentResolver.EXPECT().Get(gomock.Any()).Return(agent, nil)
			suite.mockSelfToolRegistry.EXPECT().ListDefaultEnabled().Return(map[string]bool{"get_identity": true})
			suite.mockSelfToolRepository.EXPECT().
				ListExistingNames(gomock.Any(), agent.Id, []string{"get_identity"}).
				Return([]string{"get_identity"}, nil)
			suite.mockSelfToolRepository.EXPECT().
				DeleteAllExceptNames(gomock.Any(), agent.Id, []string{"get_identity"}).
				Return(int64(0), errors.New("db down"))
		}

		t.Run("Should wrap the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenReconcilingSelfToolsBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Reconcile(ctx)

			assert.ErrorContains(t, err, "failed to delete stale self tool rows")
		})
	})

	t.Run("Given every row matches a declared self tool", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenReconcilingSelfToolsTestingSuite) {
			suite.mockAgentResolver.EXPECT().Get(gomock.Any()).Return(agent, nil)
			suite.mockSelfToolRegistry.EXPECT().ListDefaultEnabled().Return(map[string]bool{"get_identity": true})
			suite.mockSelfToolRepository.EXPECT().
				ListExistingNames(gomock.Any(), agent.Id, []string{"get_identity"}).
				Return([]string{"get_identity"}, nil)
			// No CreateAll expectation — inserting a matching row would fail the test.
			suite.mockSelfToolRepository.EXPECT().
				DeleteAllExceptNames(gomock.Any(), agent.Id, []string{"get_identity"}).
				Return(int64(0), nil)
		}

		t.Run("Should not insert anything", func(t *testing.T) {
			t.Parallel()

			suite := WhenReconcilingSelfToolsBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Reconcile(ctx)

			assert.NoError(t, err)
		})
	})

	t.Run("Given declared self tools have no rows yet", func(t *testing.T) {
		t.Parallel()

		defaults := map[string]bool{"get_identity": true, "run_command": false}
		created := map[string]bool{}

		initSuite := func(suite *WhenReconcilingSelfToolsTestingSuite) {
			suite.mockAgentResolver.EXPECT().Get(gomock.Any()).Return(agent, nil)
			suite.mockSelfToolRegistry.EXPECT().ListDefaultEnabled().Return(defaults)
			suite.mockSelfToolRepository.EXPECT().
				ListExistingNames(gomock.Any(), agent.Id, gomock.InAnyOrder([]string{"get_identity", "run_command"})).
				Return(nil, nil)
			suite.mockSelfToolRepository.EXPECT().CreateAll(gomock.Any(), gomock.Len(2)).
				DoAndReturn(func(_ context.Context, tools []*models.SelfTool) error {
					for _, tool := range tools {
						assert.Equal(t, agent.Id, tool.AgentId)
						created[tool.Name] = tool.Enabled
					}
					return nil
				})
			suite.mockSelfToolRepository.EXPECT().
				DeleteAllExceptNames(gomock.Any(), agent.Id, gomock.InAnyOrder([]string{"get_identity", "run_command"})).
				Return(int64(0), nil)
		}

		t.Run("Should insert every missing tool in one call with its default enabled value", func(t *testing.T) {
			t.Parallel()

			suite := WhenReconcilingSelfToolsBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Reconcile(ctx)

			assert.NoError(t, err)
			assert.Equal(t, defaults, created)
		})
	})

	t.Run("Given stale rows exist in the database", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenReconcilingSelfToolsTestingSuite) {
			suite.mockAgentResolver.EXPECT().Get(gomock.Any()).Return(agent, nil)
			suite.mockSelfToolRegistry.EXPECT().ListDefaultEnabled().Return(map[string]bool{"get_identity": true})
			suite.mockSelfToolRepository.EXPECT().
				ListExistingNames(gomock.Any(), agent.Id, []string{"get_identity"}).
				Return([]string{"get_identity"}, nil)
			// No CreateAll expectation — the stale cleanup happens set-based, without fetching rows.
			suite.mockSelfToolRepository.EXPECT().
				DeleteAllExceptNames(gomock.Any(), agent.Id, []string{"get_identity"}).
				Return(int64(1), nil)
		}

		t.Run("Should delete them with a single set-based call", func(t *testing.T) {
			t.Parallel()

			suite := WhenReconcilingSelfToolsBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Reconcile(ctx)

			assert.NoError(t, err)
		})
	})
}
