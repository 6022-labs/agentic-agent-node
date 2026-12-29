package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_access/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/agent_identity_access/services"
	use_cases_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_access_mocks/use_cases_mocks"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenSyncingAgentWalletTestingSuite struct {
	sut *services.AccessSynchronizer

	mockSyncSystemGrant *use_cases_mocks.MockSyncSystemGrantInterface
}

func WhenSyncingAgentWalletBeforeEach(t *testing.T) *WhenSyncingAgentWalletTestingSuite {
	mockController := gomock.NewController(t)

	mockSyncSystemGrant := use_cases_mocks.NewMockSyncSystemGrantInterface(mockController)

	return &WhenSyncingAgentWalletTestingSuite{
		sut: services.NewAccessSynchronizer(mockSyncSystemGrant),

		mockSyncSystemGrant: mockSyncSystemGrant,
	}
}

func TestWhenSyncingAgentWallet(t *testing.T) {
	t.Parallel()

	agentId := uuid.New()
	address := common_tests.RandomEthAddress().Hex()
	expected := &requests.SyncSystemGrantRequest{AgentId: agentId, Role: enums.AccessGrantRoleAgent, Address: address}

	t.Run("Given saving the grant fails", func(t *testing.T) {
		t.Parallel()

		saveErr := errors.New("db blew")

		initSuite := func(suite *WhenSyncingAgentWalletTestingSuite) {
			suite.mockSyncSystemGrant.EXPECT().Execute(gomock.Any(), expected).Return(saveErr).Times(1)
		}

		t.Run("Should propagate the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenSyncingAgentWalletBeforeEach(t)
			initSuite(suite)

			err := suite.sut.SyncAgentWallet(context.Background(), agentId, address)

			assert.ErrorIs(t, err, saveErr)
		})
	})

	t.Run("Given the grant is saved", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSyncingAgentWalletTestingSuite) {
			suite.mockSyncSystemGrant.EXPECT().Execute(gomock.Any(), expected).Return(nil).Times(1)
		}

		t.Run("Should hand the address over as the agent", func(t *testing.T) {
			t.Parallel()

			suite := WhenSyncingAgentWalletBeforeEach(t)
			initSuite(suite)

			err := suite.sut.SyncAgentWallet(context.Background(), agentId, address)

			assert.NoError(t, err)
		})
	})
}
