package services_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"testing"

	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/models"
	gateway_interfaces "github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/gateway_http_runtime/clients"
	services "github.com/6022-labs/agentic-agent-node/src/gateway_http_runtime/services/reasoning"
	clients_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_http_runtime_mocks/clients_mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenUpdatingSelfToolTestingSuite struct {
	sut *services.HttpSelfToolConfigClient

	mockClient *clients_mocks.MockClientWithResponsesInterface
}

func WhenUpdatingSelfToolBeforeEach(t *testing.T) *WhenUpdatingSelfToolTestingSuite {
	mockController := gomock.NewController(t)

	mockClient := clients_mocks.NewMockClientWithResponsesInterface(mockController)

	return &WhenUpdatingSelfToolTestingSuite{
		sut:        services.NewHttpSelfToolConfigClient(mockClient),
		mockClient: mockClient,
	}
}

func TestWhenUpdatingSelfTool(t *testing.T) {
	t.Parallel()

	t.Run("Given the runtime call fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenUpdatingSelfToolTestingSuite) {
			suite.mockClient.EXPECT().
				PutInternalConfigSelfToolsIdWithBodyWithResponse(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(nil, errors.New("runtime down"))
		}

		t.Run("Should map the transport error onto an UnavailableError", func(t *testing.T) {
			t.Parallel()

			suite := WhenUpdatingSelfToolBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Update(
				context.Background(),
				uuid.New(),
				&models.ExternalUpdateSelfToolPayload{Enabled: true},
			)

			var target *apperrors.UnavailableError
			if assert.ErrorAs(t, err, &target) {
				assert.Equal(t, "runtime_unavailable", target.Code)
			}
		})
	})

	t.Run("Given the tool does not exist", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenUpdatingSelfToolTestingSuite) {
			suite.mockClient.EXPECT().
				PutInternalConfigSelfToolsIdWithBodyWithResponse(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(&clients.PutInternalConfigSelfToolsIdResponse{
					HTTPResponse: &http.Response{StatusCode: http.StatusNotFound},
					Body:         []byte(`{"code":"not_found"}`),
				}, nil)
		}

		t.Run("Should return ErrSelfToolNotFound", func(t *testing.T) {
			t.Parallel()

			suite := WhenUpdatingSelfToolBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Update(
				context.Background(),
				uuid.New(),
				&models.ExternalUpdateSelfToolPayload{Enabled: true},
			)

			assert.ErrorIs(t, err, gateway_interfaces.ErrSelfToolNotFound)
		})
	})

	t.Run("Given the runtime answers 400", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenUpdatingSelfToolTestingSuite) {
			suite.mockClient.EXPECT().
				PutInternalConfigSelfToolsIdWithBodyWithResponse(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(&clients.PutInternalConfigSelfToolsIdResponse{
					HTTPResponse: &http.Response{StatusCode: http.StatusBadRequest},
					Body:         []byte(`{"field":"enabled","message":"enabled is required"}`),
				}, nil)
		}

		t.Run("Should map the 400 onto a ValidationError", func(t *testing.T) {
			t.Parallel()

			suite := WhenUpdatingSelfToolBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Update(
				context.Background(),
				uuid.New(),
				&models.ExternalUpdateSelfToolPayload{Enabled: true},
			)

			var validationErr *apperrors.ValidationError
			if assert.ErrorAs(t, err, &validationErr) {
				assert.Equal(t, "enabled", validationErr.Field)
			}
		})
	})

	t.Run("Given the runtime answers 500", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenUpdatingSelfToolTestingSuite) {
			suite.mockClient.EXPECT().
				PutInternalConfigSelfToolsIdWithBodyWithResponse(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(&clients.PutInternalConfigSelfToolsIdResponse{
					HTTPResponse: &http.Response{StatusCode: http.StatusInternalServerError},
				}, nil)
		}

		t.Run("Should map the 500 onto an UnavailableError", func(t *testing.T) {
			t.Parallel()

			suite := WhenUpdatingSelfToolBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Update(
				context.Background(),
				uuid.New(),
				&models.ExternalUpdateSelfToolPayload{Enabled: true},
			)

			var target *apperrors.UnavailableError
			if assert.ErrorAs(t, err, &target) {
				assert.Equal(t, "runtime_unavailable", target.Code)
			}
		})
	})

	t.Run("Given the runtime accepts the update", func(t *testing.T) {
		t.Parallel()

		id := uuid.New()

		initSuite := func(suite *WhenUpdatingSelfToolTestingSuite) {
			suite.mockClient.EXPECT().
				PutInternalConfigSelfToolsIdWithBodyWithResponse(
					gomock.Any(),
					id.String(),
					"application/json",
					gomock.Cond(func(body io.Reader) bool {
						var sent map[string]any
						return json.NewDecoder(body).Decode(&sent) == nil &&
							len(sent) == 1 && sent["enabled"] == false
					}),
				).
				Return(&clients.PutInternalConfigSelfToolsIdResponse{
					HTTPResponse: &http.Response{StatusCode: http.StatusOK},
					Body:         []byte(`{"id":"` + id.String() + `","name":"run_command","enabled":false}`),
				}, nil).
				Times(1)
		}

		t.Run("Should send the flag as the json body", func(t *testing.T) {
			t.Parallel()

			suite := WhenUpdatingSelfToolBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Update(context.Background(), id, &models.ExternalUpdateSelfToolPayload{Enabled: false})

			assert.NoError(t, err)
		})

		t.Run("Should decode the updated tool", func(t *testing.T) {
			t.Parallel()

			suite := WhenUpdatingSelfToolBeforeEach(t)
			initSuite(suite)

			payload, err := suite.sut.Update(
				context.Background(),
				id,
				&models.ExternalUpdateSelfToolPayload{Enabled: false},
			)

			assert.NoError(t, err)
			if assert.NotNil(t, payload) {
				assert.Equal(t, id.String(), payload.Id)
				assert.False(t, payload.Enabled)
			}
		})
	})
}
