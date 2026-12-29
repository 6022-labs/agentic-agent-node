package use_cases_test

import (
	"context"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/common/access"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"

	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"

	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/models"
	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases/requests"
	interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_mocks/reasoning_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenSettingLlmConfigTestingSuite struct {
	sut *use_cases.SetLlmConfig

	mockClient *interfaces_mocks.MockLLMConfigClientInterface
}

func WhenSettingLlmConfigBeforeEach(t *testing.T) *WhenSettingLlmConfigTestingSuite {
	mockController := gomock.NewController(t)

	mockClient := interfaces_mocks.NewMockLLMConfigClientInterface(mockController)

	sut := use_cases.NewSetLlmConfig(mockClient)

	return &WhenSettingLlmConfigTestingSuite{
		sut: sut,

		mockClient: mockClient,
	}
}

func generateValidSetLlmConfigRequest() *requests.SetLlmConfigRequest {
	return &requests.SetLlmConfigRequest{
		Provider: "openai",
		Model:    "gpt-4o",
		ApiKey:   "sk-secret",
		BaseUrl:  "https://api.openai.com/v1",
	}
}

func TestWhenSettingLlmConfig(t *testing.T) {
	t.Parallel()

	t.Run("Given the caller lacks the permission", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return Forbidden with permission_denied", func(t *testing.T) {
			t.Parallel()

			suite := WhenSettingLlmConfigBeforeEach(t)

			_, err := suite.sut.Execute(common_tests.ContextLackingPermission(access.ScopeLlm, access.LevelWrite), nil)

			var forbiddenErr *apperrors.ForbiddenError
			assert.ErrorAs(t, err, &forbiddenErr)
			assert.Equal(t, "permission_denied", forbiddenErr.Code)
		})
	})

	t.Run("Given an invalid request", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error without touching dependencies", func(t *testing.T) {
			t.Parallel()

			suite := WhenSettingLlmConfigBeforeEach(t)

			_, err := suite.sut.Execute(
				common_tests.ContextWithPermission(access.ScopeLlm, access.LevelWrite),
				&requests.SetLlmConfigRequest{},
			)

			var validationErr *apperrors.ValidationError
			assert.ErrorAs(t, err, &validationErr)
		})
	})

	t.Run("Given a request with a non-empty BaseUrl", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSettingLlmConfigTestingSuite) {
			suite.mockClient.EXPECT().
				Setup(gomock.Any(), gomock.Any()).
				DoAndReturn(func(_ context.Context, body *models.ExternalSetupLLMConnectionPayload) (*models.ExternalLLMConnectionPayload, error) {
					assert.Equal(t, "openai", body.Platform)
					assert.Equal(t, "gpt-4o", body.Model)
					assert.Equal(t, "sk-secret", body.ApiKey)
					assert.NotNil(t, body.BaseUrl)
					assert.Equal(t, "https://api.openai.com/v1", *body.BaseUrl)
					return &models.ExternalLLMConnectionPayload{
						Id:          "new",
						Platform:    body.Platform,
						Model:       body.Model,
						BaseUrl:     body.BaseUrl,
						SetupStatus: "established",
					}, nil
				})
		}

		t.Run(
			"Should return Ok mapping Provider to Platform and forwarding BaseUrl as a non-nil pointer",
			func(t *testing.T) {
				t.Parallel()

				suite := WhenSettingLlmConfigBeforeEach(t)
				request := generateValidSetLlmConfigRequest()
				initSuite(suite)

				resp, err := suite.sut.Execute(
					common_tests.ContextWithPermission(access.ScopeLlm, access.LevelWrite),
					request,
				)

				assert.NoError(t, err)
				assert.Equal(t, "openai", resp.Provider)
			},
		)
	})

	t.Run("Given a request with a blank BaseUrl", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSettingLlmConfigTestingSuite) {
			suite.mockClient.EXPECT().
				Setup(gomock.Any(), gomock.Any()).
				DoAndReturn(func(_ context.Context, body *models.ExternalSetupLLMConnectionPayload) (*models.ExternalLLMConnectionPayload, error) {
					assert.Nil(t, body.BaseUrl)
					return &models.ExternalLLMConnectionPayload{
						Id:       "new",
						Platform: body.Platform,
						Model:    body.Model,
					}, nil
				})
		}

		t.Run("Should pass nil for BaseUrl on the runtime payload", func(t *testing.T) {
			t.Parallel()

			suite := WhenSettingLlmConfigBeforeEach(t)
			request := generateValidSetLlmConfigRequest()
			request.BaseUrl = "   "
			initSuite(suite)

			_, err := suite.sut.Execute(common_tests.ContextWithPermission(access.ScopeLlm, access.LevelWrite), request)

			assert.NoError(t, err)
		})
	})
}
