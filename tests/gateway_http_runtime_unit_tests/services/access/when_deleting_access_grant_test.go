package services_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/gateway_http_runtime/clients"
	services "github.com/6022-labs/agentic-agent-node/src/gateway_http_runtime/services/access"
	clients_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_http_runtime_mocks/clients_mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenDeletingAccessGrantTestingSuite struct {
	sut *services.HttpAccessClient

	mockClient *clients_mocks.MockClientWithResponsesInterface
}

func WhenDeletingAccessGrantBeforeEach(t *testing.T) *WhenDeletingAccessGrantTestingSuite {
	mockController := gomock.NewController(t)

	mockClient := clients_mocks.NewMockClientWithResponsesInterface(mockController)

	return &WhenDeletingAccessGrantTestingSuite{sut: services.NewHttpAccessClient(mockClient), mockClient: mockClient}
}

func TestWhenDeletingAccessGrant(t *testing.T) {
	t.Parallel()

	t.Run("Given the runtime call fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenDeletingAccessGrantTestingSuite) {
			suite.mockClient.EXPECT().
				DeleteInternalAccessGrantsIdWithResponse(gomock.Any(), gomock.Any()).
				Return(nil, errors.New("runtime down"))
		}

		t.Run("Should map the transport error onto an UnavailableError", func(t *testing.T) {
			t.Parallel()

			suite := WhenDeletingAccessGrantBeforeEach(t)
			initSuite(suite)

			err := suite.sut.DeleteGrant(context.Background(), uuid.New())

			var unavailableErr *apperrors.UnavailableError
			assert.ErrorAs(t, err, &unavailableErr)
			assert.Equal(t, "runtime_unavailable", unavailableErr.Code)
		})
	})

	t.Run("Given the runtime answers 404", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenDeletingAccessGrantTestingSuite) {
			suite.mockClient.EXPECT().DeleteInternalAccessGrantsIdWithResponse(gomock.Any(), gomock.Any()).
				Return(&clients.DeleteInternalAccessGrantsIdResponse{
					HTTPResponse: &http.Response{StatusCode: 404},
					Body:         []byte(`{"code":"refused","message":"m"}`),
				}, nil)
		}

		t.Run("Should map the 404 onto a NotFoundError", func(t *testing.T) {
			t.Parallel()

			suite := WhenDeletingAccessGrantBeforeEach(t)
			initSuite(suite)

			err := suite.sut.DeleteGrant(context.Background(), uuid.New())

			var runtimeErr *apperrors.NotFoundError
			assert.ErrorAs(t, err, &runtimeErr)
			assert.Equal(t, "refused", runtimeErr.Code)
		})
	})

	t.Run("Given the runtime answers 204", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenDeletingAccessGrantTestingSuite) {
			suite.mockClient.EXPECT().DeleteInternalAccessGrantsIdWithResponse(gomock.Any(), gomock.Any()).
				Return(&clients.DeleteInternalAccessGrantsIdResponse{
					HTTPResponse: &http.Response{StatusCode: 204},
					Body:         []byte(``),
				}, nil)
		}

		t.Run("Should delete without error", func(t *testing.T) {
			t.Parallel()

			suite := WhenDeletingAccessGrantBeforeEach(t)
			initSuite(suite)

			err := suite.sut.DeleteGrant(context.Background(), uuid.New())

			assert.NoError(t, err)
		})
	})
}
