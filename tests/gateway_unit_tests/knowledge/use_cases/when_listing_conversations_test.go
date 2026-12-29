package use_cases_test

import (
	"testing"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/common/access"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"

	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/gateway/knowledge/models"
	"github.com/6022-labs/agentic-agent-node/src/gateway/knowledge/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/knowledge/use_cases/requests"
	interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_mocks/knowledge_mocks/services_mocks/interfaces_mocks"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenListingConversationsTestingSuite struct {
	sut *use_cases.ListConversations

	mockClient *interfaces_mocks.MockConversationClientInterface
}

func WhenListingConversationsBeforeEach(t *testing.T) *WhenListingConversationsTestingSuite {
	mockController := gomock.NewController(t)

	mockClient := interfaces_mocks.NewMockConversationClientInterface(mockController)

	return &WhenListingConversationsTestingSuite{
		sut:        use_cases.NewListConversations(mockClient),
		mockClient: mockClient,
	}
}

func TestWhenListingConversations(t *testing.T) {
	t.Parallel()

	t.Run("Given the caller lacks the permission", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return Forbidden with permission_denied", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingConversationsBeforeEach(t)

			_, err := suite.sut.Execute(
				common_tests.ContextLackingPermission(access.ScopeMemory, access.LevelRead),
				nil,
			)

			var forbiddenErr *apperrors.ForbiddenError
			assert.ErrorAs(t, err, &forbiddenErr)
			assert.Equal(t, "permission_denied", forbiddenErr.Code)
		})
	})

	t.Run("Given the runtime call fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenListingConversationsTestingSuite) {
			suite.mockClient.EXPECT().
				ListConversations(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(nil, apperrors.NewUnavailableError("runtime_unavailable", "runtime down", nil))
		}

		t.Run("Should surface the UnavailableError unchanged", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingConversationsBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(
				common_tests.ContextWithPermission(access.ScopeMemory, access.LevelRead),
				&requests.ListConversationsRequest{},
			)

			var unavailableErr *apperrors.UnavailableError
			assert.ErrorAs(t, err, &unavailableErr)
			assert.Contains(t, unavailableErr.Message, "runtime down")
		})
	})

	t.Run("Given the runtime answers 400", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenListingConversationsTestingSuite) {
			suite.mockClient.EXPECT().
				ListConversations(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(nil, apperrors.NewValidationError("callerId", "too long"))
		}

		t.Run("Should surface the ValidationError unchanged", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingConversationsBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(
				common_tests.ContextWithPermission(access.ScopeMemory, access.LevelRead),
				&requests.ListConversationsRequest{},
			)

			var validationErr *apperrors.ValidationError
			assert.ErrorAs(t, err, &validationErr)
			assert.Equal(t, "callerId", validationErr.Field)
		})
	})

	t.Run("Given the runtime receives no caller id", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenListingConversationsTestingSuite) {
			suite.mockClient.EXPECT().
				ListConversations(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(nil, apperrors.NewUnauthorizedError("missing_caller_id", "an authenticated caller id is required"))
		}

		t.Run("Should surface the UnauthorizedError unchanged", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingConversationsBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(
				common_tests.ContextWithPermission(access.ScopeMemory, access.LevelRead),
				&requests.ListConversationsRequest{},
			)

			var unauthorizedErr *apperrors.UnauthorizedError
			assert.ErrorAs(t, err, &unauthorizedErr)
			assert.Equal(t, "missing_caller_id", unauthorizedErr.Code)
		})
	})

	t.Run("Given the runtime answers 500", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenListingConversationsTestingSuite) {
			suite.mockClient.EXPECT().
				ListConversations(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(nil, apperrors.NewUnavailableError("runtime_unavailable", "runtime down", nil))
		}

		t.Run("Should surface the UnavailableError unchanged", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingConversationsBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(
				common_tests.ContextWithPermission(access.ScopeMemory, access.LevelRead),
				&requests.ListConversationsRequest{},
			)

			var unavailableErr *apperrors.UnavailableError
			assert.ErrorAs(t, err, &unavailableErr)
			assert.Equal(t, "runtime_unavailable", unavailableErr.Code)
		})
	})

	t.Run("Given the runtime returns the conversations", func(t *testing.T) {
		t.Parallel()

		now := time.Now().UTC().Truncate(time.Microsecond)

		initSuite := func(suite *WhenListingConversationsTestingSuite) {
			suite.mockClient.EXPECT().
				ListConversations(gomock.Any(), uint(1), uint(10)).
				Return(&models.ExternalListConversationsPayload{
					Page:            1,
					ElementsPerPage: 10,
					TotalElements:   1,
					Conversations: []models.ExternalConversationPayload{
						{
							ConversationId: "a",
							Name:           lo.ToPtr("ERC20 mint audit"),
							MessageCount:   3,
							CreatedAt:      now,
							UpdatedAt:      now.Add(time.Minute),
						},
					},
				}, nil)
		}

		t.Run("Should map them onto the wire response", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingConversationsBeforeEach(t)
			initSuite(suite)

			resp, err := suite.sut.Execute(
				common_tests.ContextWithPermission(access.ScopeMemory, access.LevelRead),
				&requests.ListConversationsRequest{},
			)

			assert.NoError(t, err)
			assert.Len(t, resp.Conversations, 1)
			assert.Equal(t, uint(1), resp.TotalElements)
			assert.Equal(t, "a", resp.Conversations[0].ConversationId)
			assert.Equal(t, "ERC20 mint audit", *resp.Conversations[0].Name)
			assert.Equal(t, int64(3), resp.Conversations[0].MessageCount)
			assert.Equal(t, now, resp.Conversations[0].CreatedAt)
			assert.Equal(t, now.Add(time.Minute), resp.Conversations[0].UpdatedAt)
		})
	})
}
