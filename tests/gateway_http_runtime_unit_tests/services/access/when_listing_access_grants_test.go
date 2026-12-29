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
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenListingAccessGrantsTestingSuite struct {
	sut *services.HttpAccessClient

	mockClient *clients_mocks.MockClientWithResponsesInterface
}

func WhenListingAccessGrantsBeforeEach(t *testing.T) *WhenListingAccessGrantsTestingSuite {
	mockController := gomock.NewController(t)

	mockClient := clients_mocks.NewMockClientWithResponsesInterface(mockController)

	return &WhenListingAccessGrantsTestingSuite{sut: services.NewHttpAccessClient(mockClient), mockClient: mockClient}
}

func TestWhenListingAccessGrants(t *testing.T) {
	t.Parallel()

	t.Run("Given the runtime call fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenListingAccessGrantsTestingSuite) {
			suite.mockClient.EXPECT().
				GetInternalAccessGrantsWithResponse(gomock.Any()).
				Return(nil, errors.New("runtime down"))
		}

		t.Run("Should map the transport error onto an UnavailableError", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingAccessGrantsBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.ListGrants(context.Background())

			var unavailableErr *apperrors.UnavailableError
			assert.ErrorAs(t, err, &unavailableErr)
			assert.Equal(t, "runtime_unavailable", unavailableErr.Code)
		})
	})

	t.Run("Given the runtime answers 409", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenListingAccessGrantsTestingSuite) {
			suite.mockClient.EXPECT().GetInternalAccessGrantsWithResponse(gomock.Any()).
				Return(&clients.GetInternalAccessGrantsResponse{
					HTTPResponse: &http.Response{StatusCode: 409},
					Body:         []byte(`{"code":"refused","message":"m"}`),
				}, nil)
		}

		t.Run("Should map the 409 onto a ConflictError", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingAccessGrantsBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.ListGrants(context.Background())

			var runtimeErr *apperrors.ConflictError
			assert.ErrorAs(t, err, &runtimeErr)
			assert.Equal(t, "refused", runtimeErr.Code)
		})
	})

	t.Run("Given the runtime answers 200", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenListingAccessGrantsTestingSuite) {
			suite.mockClient.EXPECT().GetInternalAccessGrantsWithResponse(gomock.Any()).
				Return(&clients.GetInternalAccessGrantsResponse{
					HTTPResponse: &http.Response{StatusCode: 200},
					Body:         []byte(`{"grants":[{"name":"Ops"}]}`),
				}, nil)
		}

		t.Run("Should return the decoded answer", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingAccessGrantsBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.ListGrants(context.Background())

			assert.NoError(t, err)
			assert.Len(t, response.Grants, 1)
			assert.Equal(t, "Ops", response.Grants[0].Name)
		})
	})
}
