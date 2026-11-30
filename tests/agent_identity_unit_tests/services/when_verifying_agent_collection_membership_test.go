package services_test

import (
	"strings"
	"testing"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_identity/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_identity/services"
	"github.com/6022-labs/agentic-agent-node/src/agent_identity/settings"
	identity_interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_identity_mocks/services_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenVerifyingAgentCollectionMembershipTestingSuite struct {
	sut *services.AgentCollectionMembershipVerifier

	mockAgentCollectionRequester *identity_interfaces_mocks.MockAgentCollectionRequesterInterface
}

func WhenVerifyingAgentCollectionMembershipBeforeEach(
	t *testing.T,
	cacheTtl time.Duration,
) *WhenVerifyingAgentCollectionMembershipTestingSuite {
	mockController := gomock.NewController(t)

	mockAgentCollectionRequester := identity_interfaces_mocks.NewMockAgentCollectionRequesterInterface(mockController)

	return &WhenVerifyingAgentCollectionMembershipTestingSuite{
		sut: services.NewAgentCollectionMembershipVerifier(
			mockAgentCollectionRequester,
			&settings.AgentIdentitySettings{
				Collections: settings.AgentIdentityCollectionsSettings{CacheTtl: cacheTtl},
			},
		),

		mockAgentCollectionRequester: mockAgentCollectionRequester,
	}
}

func TestWhenVerifyingAgentCollectionMembership(t *testing.T) {
	t.Parallel()

	collection := common_tests.RandomEthAddress()

	t.Run("Given reading the address fails", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingAgentCollectionMembershipBeforeEach(t, time.Minute)
			suite.mockAgentCollectionRequester.EXPECT().
				AddressToTokenId(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(uint64(0), assert.AnError).
				Times(1)

			member, err := suite.sut.IsMember("137", collection, common_tests.RandomEthAddress())

			assert.False(t, member)
			assert.ErrorIs(t, err, assert.AnError)
		})

		t.Run("Should read again on the next call", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingAgentCollectionMembershipBeforeEach(t, time.Minute)
			address := common_tests.RandomEthAddress()
			gomock.InOrder(
				suite.mockAgentCollectionRequester.EXPECT().
					AddressToTokenId(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
					Return(uint64(0), assert.AnError).
					Times(1),
				suite.mockAgentCollectionRequester.EXPECT().
					AddressToTokenId(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
					Return(uint64(3), nil).
					Times(1),
			)

			_, _ = suite.sut.IsMember("137", collection, address)
			member, err := suite.sut.IsMember("137", collection, address)

			assert.NoError(t, err)
			assert.True(t, member)
		})
	})

	t.Run("Given the address is registered in the collection", func(t *testing.T) {
		t.Parallel()

		t.Run("Should read its token id on the collection's chain by lowercased evm address", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingAgentCollectionMembershipBeforeEach(t, time.Minute)
			address := common_tests.RandomEthAddress()
			suite.mockAgentCollectionRequester.EXPECT().
				AddressToTokenId("137", collection, enums.AddressTypeEvm, strings.ToLower(address.Hex())).
				Return(uint64(3), nil).
				Times(1)

			_, err := suite.sut.IsMember("137", collection, address)

			assert.NoError(t, err)
		})

		t.Run("Should report a member", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingAgentCollectionMembershipBeforeEach(t, time.Minute)
			suite.mockAgentCollectionRequester.EXPECT().
				AddressToTokenId(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(uint64(3), nil).
				Times(1)

			member, err := suite.sut.IsMember("137", collection, common_tests.RandomEthAddress())

			assert.NoError(t, err)
			assert.True(t, member)
		})
	})

	t.Run("Given the address is not registered in the collection", func(t *testing.T) {
		t.Parallel()

		t.Run("Should report no member", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingAgentCollectionMembershipBeforeEach(t, time.Minute)
			suite.mockAgentCollectionRequester.EXPECT().
				AddressToTokenId(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(uint64(0), nil).
				Times(1)

			member, err := suite.sut.IsMember("137", collection, common_tests.RandomEthAddress())

			assert.NoError(t, err)
			assert.False(t, member)
		})
	})

	t.Run("Given the same address is checked twice within the TTL", func(t *testing.T) {
		t.Parallel()

		t.Run("Should read the chain once", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingAgentCollectionMembershipBeforeEach(t, time.Minute)
			address := common_tests.RandomEthAddress()
			suite.mockAgentCollectionRequester.EXPECT().
				AddressToTokenId(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(uint64(3), nil).
				Times(1)

			_, _ = suite.sut.IsMember("137", collection, address)
			member, err := suite.sut.IsMember("137", collection, address)

			assert.NoError(t, err)
			assert.True(t, member)
		})
	})

	t.Run("Given the cache is full", func(t *testing.T) {
		t.Parallel()

		t.Run("Should read a further wallet each time instead of caching it", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingAgentCollectionMembershipBeforeEach(t, time.Minute)
			suite.mockAgentCollectionRequester.EXPECT().
				AddressToTokenId(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(uint64(3), nil).
				Times(10_000 + 2)
			for range 10_000 {
				_, _ = suite.sut.IsMember("137", collection, common_tests.RandomEthAddress())
			}
			address := common_tests.RandomEthAddress()

			_, _ = suite.sut.IsMember("137", collection, address)
			member, err := suite.sut.IsMember("137", collection, address)

			assert.NoError(t, err)
			assert.True(t, member)
		})
	})

	t.Run("Given the cached answer has expired", func(t *testing.T) {
		t.Parallel()

		// A zero TTL expires every answer as soon as it is stored.
		t.Run("Should read the chain again", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingAgentCollectionMembershipBeforeEach(t, 0)
			address := common_tests.RandomEthAddress()
			gomock.InOrder(
				suite.mockAgentCollectionRequester.EXPECT().
					AddressToTokenId(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
					Return(uint64(3), nil).
					Times(1),
				suite.mockAgentCollectionRequester.EXPECT().
					AddressToTokenId(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
					Return(uint64(0), nil).
					Times(1),
			)

			_, _ = suite.sut.IsMember("137", collection, address)
			member, err := suite.sut.IsMember("137", collection, address)

			assert.NoError(t, err)
			assert.False(t, member)
		})
	})
}
