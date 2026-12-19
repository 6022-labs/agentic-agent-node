package use_cases_test

import (
	"context"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/gateway/core/use_cases"
	interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_mocks/core_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenGettingReadinessTestingSuite struct {
	sut *use_cases.GetReadiness

	mockRuntimeReadinessClient *interfaces_mocks.MockRuntimeReadinessClientInterface
}

func WhenGettingReadinessBeforeEach(t *testing.T) *WhenGettingReadinessTestingSuite {
	mockController := gomock.NewController(t)

	mockRuntimeReadinessClient := interfaces_mocks.NewMockRuntimeReadinessClientInterface(mockController)

	return &WhenGettingReadinessTestingSuite{
		sut:                        use_cases.NewGetReadiness(mockRuntimeReadinessClient),
		mockRuntimeReadinessClient: mockRuntimeReadinessClient,
	}
}

func TestWhenGettingReadiness(t *testing.T) {
	t.Parallel()

	t.Run("Given the runtime call fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingReadinessTestingSuite) {
			suite.mockRuntimeReadinessClient.EXPECT().Check(gomock.Any()).
				Return(errors.NewUnavailableError("runtime_unavailable", "down", nil))
		}

		t.Run("Should surface the UnavailableError unchanged", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingReadinessBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(context.Background())

			var target *errors.UnavailableError
			if assert.ErrorAs(t, err, &target) {
				assert.Equal(t, "runtime_unavailable", target.Code)
			}
		})
	})

	t.Run("Given the runtime serves", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingReadinessTestingSuite) {
			suite.mockRuntimeReadinessClient.EXPECT().Check(gomock.Any()).Return(nil)
		}

		t.Run("Should report ready", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingReadinessBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(context.Background())

			assert.NoError(t, err)
			assert.Equal(t, "ready", response.Status)
		})
	})
}
