package use_cases_test

import (
	"testing"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/common/access"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"

	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/models"
	gateway_interfaces "github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases"
	interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_mocks/reasoning_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenGettingLlmConfigTestingSuite struct {
	sut *use_cases.GetLlmConfig

	mockClient *interfaces_mocks.MockLLMConfigClientInterface
}

func WhenGettingLlmConfigBeforeEach(t *testing.T) *WhenGettingLlmConfigTestingSuite {
	mockController := gomock.NewController(t)

	mockClient := interfaces_mocks.NewMockLLMConfigClientInterface(mockController)

	sut := use_cases.NewGetLlmConfig(mockClient)

	return &WhenGettingLlmConfigTestingSuite{
		sut: sut,

		mockClient: mockClient,
	}
}

func TestWhenGettingLlmConfig(t *testing.T) {
	t.Parallel()

	t.Run("Given the caller lacks the permission", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return Forbidden with permission_denied", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingLlmConfigBeforeEach(t)

			_, err := suite.sut.Execute(common_tests.ContextLackingPermission(access.ScopeLlm, access.LevelRead))

			var forbiddenErr *apperrors.ForbiddenError
			assert.ErrorAs(t, err, &forbiddenErr)
			assert.Equal(t, "permission_denied", forbiddenErr.Code)
		})
	})

	t.Run("Given no LLM connection exists", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingLlmConfigTestingSuite) {
			suite.mockClient.EXPECT().Get(gomock.Any()).Return(nil, gateway_interfaces.ErrLLMConnectionNotFound)
		}

		t.Run("Should return NotFound with not_configured", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingLlmConfigBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(common_tests.ContextWithPermission(access.ScopeLlm, access.LevelRead))

			var notFoundErr *apperrors.NotFoundError
			assert.ErrorAs(t, err, &notFoundErr)
			assert.Equal(t, "not_configured", notFoundErr.Code)
		})
	})

	t.Run("Given the runtime answers 409", func(t *testing.T) {
		t.Parallel()

		runtimeErr := apperrors.NewConflictError("conflict", "resource conflict")
		initSuite := func(suite *WhenGettingLlmConfigTestingSuite) {
			suite.mockClient.EXPECT().Get(gomock.Any()).Return(nil, runtimeErr)
		}

		t.Run("Should surface the ConflictError unchanged", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingLlmConfigBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(common_tests.ContextWithPermission(access.ScopeLlm, access.LevelRead))

			assert.Same(t, runtimeErr, err)
		})
	})

	t.Run("Given the runtime call fails", func(t *testing.T) {
		t.Parallel()

		runtimeErr := apperrors.NewUnavailableError("runtime_unavailable", "the runtime is unavailable", nil)
		initSuite := func(suite *WhenGettingLlmConfigTestingSuite) {
			suite.mockClient.EXPECT().Get(gomock.Any()).Return(nil, runtimeErr)
		}

		t.Run("Should surface the UnavailableError unchanged", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingLlmConfigBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(common_tests.ContextWithPermission(access.ScopeLlm, access.LevelRead))

			assert.Same(t, runtimeErr, err)
		})
	})

	t.Run("Given the payload has a nil BaseUrl", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingLlmConfigTestingSuite) {
			suite.mockClient.EXPECT().Get(gomock.Any()).Return(&models.ExternalLLMConnectionPayload{
				Id: "abc", Platform: "ollama", Model: "llama3", SetupStatus: "established",
			}, nil)
		}

		t.Run("Should leave BaseUrl as the empty string", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingLlmConfigBeforeEach(t)
			initSuite(suite)

			resp, err := suite.sut.Execute(common_tests.ContextWithPermission(access.ScopeLlm, access.LevelRead))

			assert.NoError(t, err)
			assert.Equal(t, "", resp.BaseUrl)
		})
	})

	t.Run("Given the runtime returns the configured connection", func(t *testing.T) {
		t.Parallel()

		baseUrl := "https://api.openai.com/v1"
		initSuite := func(suite *WhenGettingLlmConfigTestingSuite) {
			suite.mockClient.EXPECT().Get(gomock.Any()).Return(&models.ExternalLLMConnectionPayload{
				Id:          "abc",
				Platform:    "openai",
				Model:       "gpt-4o",
				BaseUrl:     &baseUrl,
				SetupStatus: "established",
				CreatedAt:   time.Date(2026, 4, 27, 10, 0, 0, 0, time.UTC),
				UpdatedAt:   time.Date(2026, 4, 27, 11, 0, 0, 0, time.UTC),
			}, nil)
		}

		t.Run("Should return Ok mapping Platform to Provider and dereferencing BaseUrl", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingLlmConfigBeforeEach(t)
			initSuite(suite)

			resp, err := suite.sut.Execute(common_tests.ContextWithPermission(access.ScopeLlm, access.LevelRead))

			assert.NoError(t, err)
			assert.Equal(t, "abc", resp.Id)
			assert.Equal(t, "openai", resp.Provider)
			assert.Equal(t, "gpt-4o", resp.Model)
			assert.Equal(t, baseUrl, resp.BaseUrl)
			assert.Equal(t, "established", resp.SetupStatus)
		})
	})
}
