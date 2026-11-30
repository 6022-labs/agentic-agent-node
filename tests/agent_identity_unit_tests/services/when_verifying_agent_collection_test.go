package services_test

import (
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_identity/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_identity/services"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	runtime_common_settings "github.com/6022-labs/agentic-agent-node/src/runtime_common/settings"
	identity_interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_identity_mocks/services_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenVerifyingAgentCollectionTestingSuite struct {
	sut *services.AgentCollectionVerifier

	mockAgentCollectionsManagerRequester *identity_interfaces_mocks.MockAgentCollectionsManagerRequesterInterface
}

func WhenVerifyingAgentCollectionBeforeEach(t *testing.T) *WhenVerifyingAgentCollectionTestingSuite {
	mockController := gomock.NewController(t)

	mockAgentCollectionsManagerRequester :=
		identity_interfaces_mocks.NewMockAgentCollectionsManagerRequesterInterface(mockController)

	return &WhenVerifyingAgentCollectionTestingSuite{
		sut: services.NewAgentCollectionVerifier(
			&runtime_common_settings.AgentCollectionsManagersSettings{"137": common_tests.RandomEthAddress()},
			mockAgentCollectionsManagerRequester,
		),

		mockAgentCollectionsManagerRequester: mockAgentCollectionsManagerRequester,
	}
}

func TestWhenVerifyingAgentCollection(t *testing.T) {
	t.Parallel()

	t.Run("Given a chain the node has no manager for", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return ErrCollectionChainUnreachable without reading the chain", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingAgentCollectionBeforeEach(t)

			failed, err := suite.sut.VerifyAll(
				[]models.AgentCollectionRef{{ChainId: "8453", Address: common_tests.RandomEthAddress()}},
			)

			assert.Equal(t, 0, failed)
			assert.ErrorIs(t, err, apperrors.ErrCollectionChainUnreachable)
		})
	})

	t.Run("Given asking the manager about the collection fails", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return an UnavailableError", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingAgentCollectionBeforeEach(t)
			suite.mockAgentCollectionsManagerRequester.EXPECT().
				IsKnownCollection(gomock.Any(), gomock.Any()).
				Return(false, assert.AnError).
				Times(1)

			failed, err := suite.sut.VerifyAll(
				[]models.AgentCollectionRef{{ChainId: "137", Address: common_tests.RandomEthAddress()}},
			)

			assert.Equal(t, 0, failed)
			var unavailableError *apperrors.UnavailableError
			if assert.ErrorAs(t, err, &unavailableError) {
				assert.Equal(t, "collection_lookup_failed", unavailableError.Code)
			}
		})
	})

	t.Run("Given the manager does not govern the collection", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return ErrUnknownCollection", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingAgentCollectionBeforeEach(t)
			suite.mockAgentCollectionsManagerRequester.EXPECT().
				IsKnownCollection(gomock.Any(), gomock.Any()).
				Return(false, nil).
				Times(1)

			failed, err := suite.sut.VerifyAll(
				[]models.AgentCollectionRef{{ChainId: "137", Address: common_tests.RandomEthAddress()}},
			)

			assert.Equal(t, 0, failed)
			assert.ErrorIs(t, err, apperrors.ErrUnknownCollection)
		})
	})

	t.Run("Given a collection the manager governs", func(t *testing.T) {
		t.Parallel()

		t.Run("Should ask the manager on the collection's chain", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingAgentCollectionBeforeEach(t)
			collection := common_tests.RandomEthAddress()
			suite.mockAgentCollectionsManagerRequester.EXPECT().
				IsKnownCollection("137", collection).
				Return(true, nil).
				Times(1)

			failed, err := suite.sut.VerifyAll([]models.AgentCollectionRef{{ChainId: "137", Address: collection}})

			assert.Equal(t, -1, failed)
			assert.NoError(t, err)
		})

		t.Run("Should read a collection listed twice once", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingAgentCollectionBeforeEach(t)
			collection := models.AgentCollectionRef{ChainId: "137", Address: common_tests.RandomEthAddress()}
			suite.mockAgentCollectionsManagerRequester.EXPECT().
				IsKnownCollection(gomock.Any(), gomock.Any()).
				Return(true, nil).
				Times(1)

			_, err := suite.sut.VerifyAll([]models.AgentCollectionRef{collection, collection})

			assert.NoError(t, err)
		})
	})

	t.Run("Given the second of several collections is unknown", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return its index", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingAgentCollectionBeforeEach(t)
			known := common_tests.RandomEthAddress()
			unknown := common_tests.RandomEthAddress()
			suite.mockAgentCollectionsManagerRequester.EXPECT().
				IsKnownCollection("137", known).
				Return(true, nil).
				Times(1)
			suite.mockAgentCollectionsManagerRequester.EXPECT().
				IsKnownCollection("137", unknown).
				Return(false, nil).
				Times(1)

			failed, err := suite.sut.VerifyAll([]models.AgentCollectionRef{
				{ChainId: "137", Address: known},
				{ChainId: "137", Address: unknown},
			})

			assert.Equal(t, 1, failed)
			assert.ErrorIs(t, err, apperrors.ErrUnknownCollection)
		})
	})
}
