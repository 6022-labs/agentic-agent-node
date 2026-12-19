package services_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"testing/synctest"
	"time"

	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/gateway_http_runtime/clients"
	services "github.com/6022-labs/agentic-agent-node/src/gateway_http_runtime/services/core"
	clients_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_http_runtime_mocks/clients_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenCheckingRuntimeReadinessTestingSuite struct {
	sut *services.HttpRuntimeReadinessClient

	mockClient *clients_mocks.MockClientWithResponsesInterface
}

func WhenCheckingRuntimeReadinessBeforeEach(t *testing.T) *WhenCheckingRuntimeReadinessTestingSuite {
	mockController := gomock.NewController(t)

	mockClient := clients_mocks.NewMockClientWithResponsesInterface(mockController)

	return &WhenCheckingRuntimeReadinessTestingSuite{
		sut:        services.NewHttpRuntimeReadinessClient(mockClient),
		mockClient: mockClient,
	}
}

func TestWhenCheckingRuntimeReadiness(t *testing.T) {
	t.Parallel()

	t.Run("Given the runtime call fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenCheckingRuntimeReadinessTestingSuite) {
			suite.mockClient.EXPECT().
				GetInternalReadyWithResponse(gomock.Any()).
				Return(nil, errors.New("runtime down"))
		}

		t.Run("Should map the transport error onto an UnavailableError", func(t *testing.T) {
			t.Parallel()

			suite := WhenCheckingRuntimeReadinessBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Check(context.Background())

			var target *apperrors.UnavailableError
			if assert.ErrorAs(t, err, &target) {
				assert.Equal(t, "runtime_unavailable", target.Code)
			}
		})
	})

	t.Run("Given the runtime never answers", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return an UnavailableError after two seconds", func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				suite := WhenCheckingRuntimeReadinessBeforeEach(t)
				suite.mockClient.EXPECT().
					GetInternalReadyWithResponse(gomock.Any()).
					DoAndReturn(func(
						ctx context.Context,
						_ ...clients.RequestEditorFn,
					) (*clients.GetInternalReadyResponse, error) {
						<-ctx.Done()
						return nil, ctx.Err()
					})
				startedAt := time.Now()

				err := suite.sut.Check(context.Background())

				var target *apperrors.UnavailableError
				assert.ErrorAs(t, err, &target)
				assert.Equal(t, 2*time.Second, time.Since(startedAt))
			})
		})
	})

	t.Run("Given the runtime answers 500", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenCheckingRuntimeReadinessTestingSuite) {
			suite.mockClient.EXPECT().
				GetInternalReadyWithResponse(gomock.Any()).
				Return(&clients.GetInternalReadyResponse{
					HTTPResponse: &http.Response{StatusCode: http.StatusInternalServerError},
					Body:         []byte(`{"code":"boom"}`),
				}, nil)
		}

		t.Run("Should return an UnavailableError", func(t *testing.T) {
			t.Parallel()

			suite := WhenCheckingRuntimeReadinessBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Check(context.Background())

			var target *apperrors.UnavailableError
			assert.ErrorAs(t, err, &target)
		})
	})

	t.Run("Given the runtime answers 204", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenCheckingRuntimeReadinessTestingSuite) {
			suite.mockClient.EXPECT().
				GetInternalReadyWithResponse(gomock.Any()).
				Return(&clients.GetInternalReadyResponse{
					HTTPResponse: &http.Response{StatusCode: http.StatusNoContent},
				}, nil)
		}

		t.Run("Should consider it ready", func(t *testing.T) {
			t.Parallel()

			suite := WhenCheckingRuntimeReadinessBeforeEach(t)
			initSuite(suite)

			assert.NoError(t, suite.sut.Check(context.Background()))
		})
	})
}
