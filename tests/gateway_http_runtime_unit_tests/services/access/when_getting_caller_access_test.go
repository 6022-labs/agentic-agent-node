package services_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/models"
	"github.com/6022-labs/agentic-agent-node/src/gateway_http_runtime/clients"
	services "github.com/6022-labs/agentic-agent-node/src/gateway_http_runtime/services/access"
	clients_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_http_runtime_mocks/clients_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenGettingCallerAccessTestingSuite struct {
	sut *services.HttpAccessClient

	mockClient *clients_mocks.MockClientWithResponsesInterface
}

func WhenGettingCallerAccessBeforeEach(t *testing.T) *WhenGettingCallerAccessTestingSuite {
	mockController := gomock.NewController(t)

	mockClient := clients_mocks.NewMockClientWithResponsesInterface(mockController)

	return &WhenGettingCallerAccessTestingSuite{sut: services.NewHttpAccessClient(mockClient), mockClient: mockClient}
}

func TestWhenGettingCallerAccess(t *testing.T) {
	t.Parallel()

	t.Run("Given the runtime call fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingCallerAccessTestingSuite) {
			suite.mockClient.EXPECT().
				PostInternalAccessCallerWithBodyWithResponse(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(nil, errors.New("runtime down"))
		}

		t.Run("Should map the transport error onto an UnavailableError", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingCallerAccessBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.GetCallerAccess(
				context.Background(),
				&models.ExternalGetCallerAccessPayload{ApiKey: "ank_key"},
			)

			var unavailableErr *apperrors.UnavailableError
			assert.ErrorAs(t, err, &unavailableErr)
			assert.Equal(t, "runtime_unavailable", unavailableErr.Code)
		})
	})

	t.Run("Given the runtime answers 401", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingCallerAccessTestingSuite) {
			suite.mockClient.EXPECT().
				PostInternalAccessCallerWithBodyWithResponse(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(&clients.PostInternalAccessCallerResponse{
					HTTPResponse: &http.Response{StatusCode: 401},
					Body:         []byte(`{"code":"refused","message":"m"}`),
				}, nil)
		}

		t.Run("Should map the 401 onto an UnauthorizedError", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingCallerAccessBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.GetCallerAccess(
				context.Background(),
				&models.ExternalGetCallerAccessPayload{ApiKey: "ank_key"},
			)

			var runtimeErr *apperrors.UnauthorizedError
			assert.ErrorAs(t, err, &runtimeErr)
			assert.Equal(t, "refused", runtimeErr.Code)
		})
	})

	t.Run("Given the runtime answers 200", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingCallerAccessTestingSuite) {
			suite.mockClient.EXPECT().
				PostInternalAccessCallerWithBodyWithResponse(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(&clients.PostInternalAccessCallerResponse{
					HTTPResponse: &http.Response{StatusCode: 200},
					Body:         []byte(`{"callerId":"caller","minted":true}`),
				}, nil)
		}

		t.Run("Should return the decoded answer", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingCallerAccessBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.GetCallerAccess(
				context.Background(),
				&models.ExternalGetCallerAccessPayload{ApiKey: "ank_key"},
			)

			assert.NoError(t, err)
			assert.Equal(t, "caller", response.CallerId)
			assert.True(t, response.Minted)
		})
	})
}
