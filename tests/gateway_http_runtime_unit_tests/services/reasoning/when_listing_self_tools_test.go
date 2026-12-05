package services_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/gateway_http_runtime/clients"
	services "github.com/6022-labs/agentic-agent-node/src/gateway_http_runtime/services/reasoning"
	clients_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_http_runtime_mocks/clients_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenListingSelfToolsTestingSuite struct {
	sut *services.HttpSelfToolConfigClient

	mockClient *clients_mocks.MockClientWithResponsesInterface
}

func WhenListingSelfToolsBeforeEach(t *testing.T) *WhenListingSelfToolsTestingSuite {
	mockController := gomock.NewController(t)

	mockClient := clients_mocks.NewMockClientWithResponsesInterface(mockController)

	return &WhenListingSelfToolsTestingSuite{
		sut:        services.NewHttpSelfToolConfigClient(mockClient),
		mockClient: mockClient,
	}
}

func TestWhenListingSelfTools(t *testing.T) {
	t.Parallel()

	t.Run("Given the runtime call fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenListingSelfToolsTestingSuite) {
			suite.mockClient.EXPECT().
				GetInternalConfigSelfToolsWithResponse(gomock.Any()).
				Return(nil, errors.New("runtime down"))
		}

		t.Run("Should map the transport error onto an UnavailableError", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingSelfToolsBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.List(context.Background())

			var target *apperrors.UnavailableError
			if assert.ErrorAs(t, err, &target) {
				assert.Equal(t, "runtime_unavailable", target.Code)
			}
		})
	})

	t.Run("Given the runtime answers 500", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenListingSelfToolsTestingSuite) {
			suite.mockClient.EXPECT().
				GetInternalConfigSelfToolsWithResponse(gomock.Any()).
				Return(&clients.GetInternalConfigSelfToolsResponse{
					HTTPResponse: &http.Response{StatusCode: http.StatusInternalServerError},
				}, nil)
		}

		t.Run("Should map the 500 onto an UnavailableError", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingSelfToolsBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.List(context.Background())

			var target *apperrors.UnavailableError
			if assert.ErrorAs(t, err, &target) {
				assert.Equal(t, "runtime_unavailable", target.Code)
			}
		})
	})

	t.Run("Given the runtime returns the configured tools", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenListingSelfToolsTestingSuite) {
			suite.mockClient.EXPECT().
				GetInternalConfigSelfToolsWithResponse(gomock.Any()).
				Return(&clients.GetInternalConfigSelfToolsResponse{
					HTTPResponse: &http.Response{StatusCode: http.StatusOK},
					Body: []byte(
						`{"tools":[{"id":"tool-1","name":"run_command","description":"runs a command","enabled":true}]}`,
					),
				}, nil)
		}

		t.Run("Should decode the tools payload", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingSelfToolsBeforeEach(t)
			initSuite(suite)

			payload, err := suite.sut.List(context.Background())

			assert.NoError(t, err)
			if assert.NotNil(t, payload) && assert.Len(t, payload.Tools, 1) {
				assert.Equal(t, "tool-1", payload.Tools[0].Id)
				assert.Equal(t, "run_command", payload.Tools[0].Name)
				assert.True(t, payload.Tools[0].Enabled)
			}
		})
	})
}
