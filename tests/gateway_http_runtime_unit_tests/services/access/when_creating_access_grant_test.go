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

type WhenCreatingAccessGrantTestingSuite struct {
	sut *services.HttpAccessClient

	mockClient *clients_mocks.MockClientWithResponsesInterface
}

func WhenCreatingAccessGrantBeforeEach(t *testing.T) *WhenCreatingAccessGrantTestingSuite {
	mockController := gomock.NewController(t)

	mockClient := clients_mocks.NewMockClientWithResponsesInterface(mockController)

	return &WhenCreatingAccessGrantTestingSuite{sut: services.NewHttpAccessClient(mockClient), mockClient: mockClient}
}

func TestWhenCreatingAccessGrant(t *testing.T) {
	t.Parallel()

	t.Run("Given the runtime call fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenCreatingAccessGrantTestingSuite) {
			suite.mockClient.EXPECT().
				PostInternalAccessGrantsWithBodyWithResponse(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(nil, errors.New("runtime down"))
		}

		t.Run("Should map the transport error onto an UnavailableError", func(t *testing.T) {
			t.Parallel()

			suite := WhenCreatingAccessGrantBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.CreateGrant(context.Background(), &models.ExternalSaveAccessGrantPayload{Name: "Ops"})

			var unavailableErr *apperrors.UnavailableError
			assert.ErrorAs(t, err, &unavailableErr)
			assert.Equal(t, "runtime_unavailable", unavailableErr.Code)
		})
	})

	t.Run("Given the runtime answers 409", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenCreatingAccessGrantTestingSuite) {
			suite.mockClient.EXPECT().
				PostInternalAccessGrantsWithBodyWithResponse(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(&clients.PostInternalAccessGrantsResponse{
					HTTPResponse: &http.Response{StatusCode: 409},
					Body:         []byte(`{"code":"refused","message":"m"}`),
				}, nil)
		}

		t.Run("Should map the 409 onto a ConflictError", func(t *testing.T) {
			t.Parallel()

			suite := WhenCreatingAccessGrantBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.CreateGrant(context.Background(), &models.ExternalSaveAccessGrantPayload{Name: "Ops"})

			var runtimeErr *apperrors.ConflictError
			assert.ErrorAs(t, err, &runtimeErr)
			assert.Equal(t, "refused", runtimeErr.Code)
		})
	})

	t.Run("Given the runtime answers 201", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenCreatingAccessGrantTestingSuite) {
			suite.mockClient.EXPECT().
				PostInternalAccessGrantsWithBodyWithResponse(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(&clients.PostInternalAccessGrantsResponse{
					HTTPResponse: &http.Response{StatusCode: 201},
					Body:         []byte(`{"name":"Ops","apiKey":"ank_key"}`),
				}, nil)
		}

		t.Run("Should return the decoded answer", func(t *testing.T) {
			t.Parallel()

			suite := WhenCreatingAccessGrantBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.CreateGrant(
				context.Background(),
				&models.ExternalSaveAccessGrantPayload{Name: "Ops"},
			)

			assert.NoError(t, err)
			assert.Equal(t, "Ops", response.Name)
			assert.Equal(t, "ank_key", *response.ApiKey)
		})
	})
}
