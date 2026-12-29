package use_cases_test

import (
	"context"
	"errors"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_access/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/common/access"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	repositories_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_access_mocks/repositories_mocks"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/model_builders"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenListingAccessGrantsTestingSuite struct {
	sut *use_cases.ListAccessGrants

	mockAccessGrantRepository *repositories_mocks.MockAccessGrantRepositoryInterface
}

func WhenListingAccessGrantsBeforeEach(t *testing.T) *WhenListingAccessGrantsTestingSuite {
	mockController := gomock.NewController(t)

	mockAccessGrantRepository := repositories_mocks.NewMockAccessGrantRepositoryInterface(mockController)

	return &WhenListingAccessGrantsTestingSuite{
		sut: use_cases.NewListAccessGrants(mockAccessGrantRepository),

		mockAccessGrantRepository: mockAccessGrantRepository,
	}
}

func TestWhenListingAccessGrants(t *testing.T) {
	t.Parallel()

	t.Run("Given listing the grants fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenListingAccessGrantsTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().List(gomock.Any()).Return(nil, errors.New("db blew"))
		}

		t.Run("Should return an InternalError", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingAccessGrantsBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(context.Background())

			var appErr *apperrors.InternalError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "list_failed", appErr.Code)
		})
	})

	t.Run("Given the owner and a wallet", func(t *testing.T) {
		t.Parallel()

		owner := model_builders.NewAccessGrantBuilder().
			WithRole(enums.AccessGrantRoleOwner).
			WithPermissions(access.Permissions{}).
			Build()
		wallet := model_builders.NewAccessGrantBuilder().Build()

		initSuite := func(suite *WhenListingAccessGrantsTestingSuite) {
			suite.mockAccessGrantRepository.EXPECT().
				List(gomock.Any()).
				Return([]models.AccessGrant{*owner, *wallet}, nil)
		}

		t.Run("Should show the owner with every permission and the wallet with its own", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingAccessGrantsBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(context.Background())

			assert.NoError(t, err)
			assert.Len(t, response.Grants, 2)
			assert.Equal(t, access.NewFullPermissions(), response.Grants[0].Permissions)
			assert.Equal(t, wallet.Permissions, response.Grants[1].Permissions)
		})
	})
}
