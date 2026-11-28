package services_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/gateway_http_runtime/clients"
	services "github.com/6022-labs/agentic-agent-node/src/gateway_http_runtime/services/payment"
	clients_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_http_runtime_mocks/clients_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenReleasingPaymentReceiveNonceTestingSuite struct {
	sut *services.HttpPaymentReceiveAccessClient

	mockClient *clients_mocks.MockClientWithResponsesInterface
}

func WhenReleasingPaymentReceiveNonceBeforeEach(t *testing.T) *WhenReleasingPaymentReceiveNonceTestingSuite {
	mockController := gomock.NewController(t)

	mockClient := clients_mocks.NewMockClientWithResponsesInterface(mockController)

	return &WhenReleasingPaymentReceiveNonceTestingSuite{
		sut:        services.NewHttpPaymentReceiveAccessClient(mockClient),
		mockClient: mockClient,
	}
}

func TestWhenReleasingPaymentReceiveNonceOverHttp(t *testing.T) {
	t.Parallel()

	t.Run("Given the runtime fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenReleasingPaymentReceiveNonceTestingSuite) {
			suite.mockClient.EXPECT().
				PostInternalPaymentReceiveAccessReleaseWithBodyWithResponse(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(&clients.PostInternalPaymentReceiveAccessReleaseResponse{
					HTTPResponse: &http.Response{StatusCode: http.StatusInternalServerError},
					Body:         []byte(`{"code":"release_payment_receive_nonce_failed","message":"boom"}`),
				}, nil)
		}

		t.Run("Should map it to an application error", func(t *testing.T) {
			t.Parallel()

			suite := WhenReleasingPaymentReceiveNonceBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Release(context.Background(), gatePayerAddress, "171")

			var unavailableError *apperrors.UnavailableError
			assert.ErrorAs(t, err, &unavailableError)
		})
	})

	t.Run("Given the runtime releases the nonce", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenReleasingPaymentReceiveNonceTestingSuite) {
			suite.mockClient.EXPECT().
				PostInternalPaymentReceiveAccessReleaseWithBodyWithResponse(
					gomock.Any(),
					"application/json",
					gomock.Any(),
				).
				DoAndReturn(func(
					_ context.Context,
					_ string,
					body io.Reader,
					_ ...clients.RequestEditorFn,
				) (*clients.PostInternalPaymentReceiveAccessReleaseResponse, error) {
					// The body is hand-marshalled, so its exact keys are the contract.
					var sent map[string]string
					assert.NoError(t, json.NewDecoder(body).Decode(&sent))
					assert.Equal(t, gatePayerAddress, sent["payer"])
					assert.Equal(t, "171", sent["nonce"])
					return &clients.PostInternalPaymentReceiveAccessReleaseResponse{
						HTTPResponse: &http.Response{StatusCode: http.StatusNoContent},
					}, nil
				})
		}

		t.Run("Should send the payer and nonce", func(t *testing.T) {
			t.Parallel()

			suite := WhenReleasingPaymentReceiveNonceBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Release(context.Background(), gatePayerAddress, "171")

			assert.NoError(t, err)
		})
	})
}
