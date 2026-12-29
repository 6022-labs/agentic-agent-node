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
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenUpdatingAccessGrantTestingSuite struct {
	sut *services.HttpAccessClient

	mockClient *clients_mocks.MockClientWithResponsesInterface
}

func WhenUpdatingAccessGrantBeforeEach(t *testing.T) *WhenUpdatingAccessGrantTestingSuite {
	mockController := gomock.NewController(t)

	mockClient := clients_mocks.NewMockClientWithResponsesInterface(mockController)

	return &WhenUpdatingAccessGrantTestingSuite{sut: services.NewHttpAccessClient(mockClient), mockClient: mockClient}
}

func TestWhenUpdatingAccessGrant(t *testing.T) {
	t.Parallel()

	t.Run("Given the runtime call fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenUpdatingAccessGrantTestingSuite) {
			suite.mockClient.EXPECT().
				PutInternalAccessGrantsIdWithBodyWithResponse(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(nil, errors.New("runtime down"))
		}

		t.Run("Should map the transport error onto an UnavailableError", func(t *testing.T) {
			t.Parallel()

			suite := WhenUpdatingAccessGrantBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.UpdateGrant(
				context.Background(),
				uuid.New(),
				&models.ExternalSaveAccessGrantPayload{Name: "Ops"},
			)

			var unavailableErr *apperrors.UnavailableError
			assert.ErrorAs(t, err, &unavailableErr)
			assert.Equal(t, "runtime_unavailable", unavailableErr.Code)
		})
	})

	t.Run("Given the runtime answers 404", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenUpdatingAccessGrantTestingSuite) {
			suite.mockClient.EXPECT().
				PutInternalAccessGrantsIdWithBodyWithResponse(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(&clients.PutInternalAccessGrantsIdResponse{
					HTTPResponse: &http.Response{StatusCode: 404},
					Body:         []byte(`{"code":"refused","message":"m"}`),
				}, nil)
		}

		t.Run("Should map the 404 onto a NotFoundError", func(t *testing.T) {
			t.Parallel()

			suite := WhenUpdatingAccessGrantBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.UpdateGrant(
				context.Background(),
				uuid.New(),
				&models.ExternalSaveAccessGrantPayload{Name: "Ops"},
			)

			var runtimeErr *apperrors.NotFoundError
			assert.ErrorAs(t, err, &runtimeErr)
			assert.Equal(t, "refused", runtimeErr.Code)
		})
	})

	t.Run("Given the runtime answers 200", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenUpdatingAccessGrantTestingSuite) {
			suite.mockClient.EXPECT().
				PutInternalAccessGrantsIdWithBodyWithResponse(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(&clients.PutInternalAccessGrantsIdResponse{
					HTTPResponse: &http.Response{StatusCode: 200},
					Body:         []byte(`{"name":"Ops"}`),
				}, nil)
		}

		t.Run("Should return the decoded answer", func(t *testing.T) {
			t.Parallel()

			suite := WhenUpdatingAccessGrantBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.UpdateGrant(
				context.Background(),
				uuid.New(),
				&models.ExternalSaveAccessGrantPayload{Name: "Ops"},
			)

			assert.NoError(t, err)
			assert.Equal(t, "Ops", response.Name)
		})
	})
}
