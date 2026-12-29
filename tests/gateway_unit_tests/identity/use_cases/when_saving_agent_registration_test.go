package use_cases_test

import (
	"context"
	"mime/multipart"
	"strings"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/common/access"
	"github.com/google/uuid"

	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/helpers"
	"github.com/6022-labs/agentic-agent-node/src/gateway/identity/models"
	"github.com/6022-labs/agentic-agent-node/src/gateway/identity/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/identity/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway/identity/use_cases/responses"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_mocks/identity_mocks/services_mocks/interfaces_mocks"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenSavingAgentRegistrationTestingSuite struct {
	sut *use_cases.SaveAgentRegistration

	mockClient *interfaces_mocks.MockAgentRegistrationClientInterface
}

func WhenSavingAgentRegistrationBeforeEach(t *testing.T) *WhenSavingAgentRegistrationTestingSuite {
	mockController := gomock.NewController(t)
	mockClient := interfaces_mocks.NewMockAgentRegistrationClientInterface(mockController)
	sut := use_cases.NewSaveAgentRegistration(mockClient)
	return &WhenSavingAgentRegistrationTestingSuite{sut: sut, mockClient: mockClient}
}

func TestWhenSavingAgentRegistration(t *testing.T) {
	t.Parallel()

	t.Run("Given the caller lacks the permission", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return Forbidden with permission_denied", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentRegistrationBeforeEach(t)

			_, err := suite.sut.Execute(
				common_tests.ContextLackingPermission(access.ScopeIdentity, access.LevelWrite),
				nil,
			)

			var forbiddenErr *apperrors.ForbiddenError
			assert.ErrorAs(t, err, &forbiddenErr)
			assert.Equal(t, "permission_denied", forbiddenErr.Code)
		})
	})

	owner := strings.ToLower(common_tests.RandomEthAddress().Hex())
	ownerCtx := helpers.ContextWithCallerId(
		common_tests.ContextWithPermission(access.ScopeIdentity, access.LevelWrite),
		owner,
	)
	validRequest := func() *requests.SaveAgentRegistrationRequest {
		return &requests.SaveAgentRegistrationRequest{
			ChainIdRequest:    requests.ChainIdRequest{ChainId: "80002"},
			CollectionAddress: "0x2222222222222222222222222222222222222222",
			Name:              "Alice",
			AttributesRaw:     `{"role":"assistant"}`,
			Image:             &multipart.FileHeader{Filename: "avatar.png", Size: 128},
		}
	}

	t.Run("Given an invalid request", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error without touching dependencies", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentRegistrationBeforeEach(t)

			_, err := suite.sut.Execute(ownerCtx, &requests.SaveAgentRegistrationRequest{Name: "Alice"})

			var validationErr *apperrors.ValidationError
			assert.ErrorAs(t, err, &validationErr)
		})
	})

	t.Run("Given the caller is an API key", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSavingAgentRegistrationTestingSuite) {
			namesNoOwner := gomock.Cond(func(payload *models.ExternalSaveAgentRegistrationPayload) bool {
				return payload.Owner == ""
			})
			suite.mockClient.EXPECT().
				Save(gomock.Any(), namesNoOwner).
				Return(&models.ExternalAgentRegistrationPayload{Name: "Alice"}, nil).
				Times(1)
		}

		t.Run("Should forward no owner", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentRegistrationBeforeEach(t)
			initSuite(suite)
			ctx := helpers.ContextWithCallerId(
				common_tests.ContextWithPermission(access.ScopeIdentity, access.LevelWrite),
				"api-key:"+uuid.NewString(),
			)

			_, err := suite.sut.Execute(ctx, validRequest())

			assert.NoError(t, err)
		})
	})

	t.Run("Given the runtime call fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSavingAgentRegistrationTestingSuite) {
			suite.mockClient.EXPECT().Save(gomock.Any(), gomock.Any()).
				Return(nil, apperrors.NewUnavailableError("runtime_unavailable", "runtime down", nil))
		}

		t.Run("Should surface the UnavailableError unchanged", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentRegistrationBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ownerCtx, validRequest())

			var unavailableErr *apperrors.UnavailableError
			assert.ErrorAs(t, err, &unavailableErr)
			assert.Equal(t, "runtime_unavailable", unavailableErr.Code)
		})
	})

	t.Run("Given the runtime answers 400", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSavingAgentRegistrationTestingSuite) {
			suite.mockClient.EXPECT().Save(gomock.Any(), gomock.Any()).
				Return(nil, apperrors.NewValidationError("invalid_name", "name is invalid"))
		}

		t.Run("Should surface the ValidationError unchanged", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentRegistrationBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ownerCtx, validRequest())

			var validationErr *apperrors.ValidationError
			assert.ErrorAs(t, err, &validationErr)
			assert.Equal(t, "invalid_name", validationErr.Field)
		})
	})

	t.Run("Given the runtime answers 500", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSavingAgentRegistrationTestingSuite) {
			suite.mockClient.EXPECT().Save(gomock.Any(), gomock.Any()).
				Return(nil, apperrors.NewUnavailableError("runtime_unavailable", "runtime down", nil))
		}

		t.Run("Should surface the UnavailableError unchanged", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentRegistrationBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(ownerCtx, validRequest())

			var unavailableErr *apperrors.UnavailableError
			assert.ErrorAs(t, err, &unavailableErr)
			assert.Equal(t, "runtime_unavailable", unavailableErr.Code)
		})
	})

	t.Run("Given the runtime saves the registration draft", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSavingAgentRegistrationTestingSuite) *models.ExternalSaveAgentRegistrationPayload {
			forwarded := &models.ExternalSaveAgentRegistrationPayload{}
			suite.mockClient.EXPECT().Save(gomock.Any(), gomock.Any()).DoAndReturn(
				func(_ context.Context, body *models.ExternalSaveAgentRegistrationPayload) (*models.ExternalAgentRegistrationPayload, error) {
					*forwarded = *body
					return &models.ExternalAgentRegistrationPayload{
						Name:       body.Name,
						EnsRecords: []models.ExternalKeyValue{{Key: "url", Value: "https://agent.example.com"}},
					}, nil
				})
			return forwarded
		}

		t.Run("Should forward the authenticated caller as the checksummed owner", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentRegistrationBeforeEach(t)
			forwarded := initSuite(suite)

			_, err := suite.sut.Execute(ownerCtx, validRequest())

			assert.NoError(t, err)
			assert.Equal(t, common.HexToAddress(owner).Hex(), forwarded.Owner)
			assert.Equal(t, "Alice", forwarded.Name)
		})

		t.Run("Should return the saved registration", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentRegistrationBeforeEach(t)
			initSuite(suite)

			resp, err := suite.sut.Execute(ownerCtx, validRequest())

			assert.NoError(t, err)
			assert.Equal(t, "Alice", resp.Name)
			assert.Equal(t, []responses.KeyValue{{Key: "url", Value: "https://agent.example.com"}}, resp.EnsRecords)
		})
	})
}
