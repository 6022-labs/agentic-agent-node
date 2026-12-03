package services_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/gateway_http_runtime/clients"
	services "github.com/6022-labs/agentic-agent-node/src/gateway_http_runtime/services/payment"
	clients_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_http_runtime_mocks/clients_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenGettingPaymentTokenTestingSuite struct {
	sut *services.HttpPaymentTokenClient

	mockClient *clients_mocks.MockClientWithResponsesInterface
}

func WhenGettingPaymentTokenBeforeEach(t *testing.T) *WhenGettingPaymentTokenTestingSuite {
	mockController := gomock.NewController(t)

	mockClient := clients_mocks.NewMockClientWithResponsesInterface(mockController)

	return &WhenGettingPaymentTokenTestingSuite{
		sut:        services.NewHttpPaymentTokenClient(mockClient),
		mockClient: mockClient,
	}
}

func TestWhenGettingPaymentToken(t *testing.T) {
	t.Parallel()

	const network = "eip155:80002"
	const asset = "0x41e94eb019c0762f9bfcf9fb1e58725bfb0e7582"
	params := &clients.GetInternalConfigPaymentTokensParams{Network: network, Asset: asset}

	t.Run("Given the runtime call fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingPaymentTokenTestingSuite) {
			suite.mockClient.EXPECT().
				GetInternalConfigPaymentTokensWithResponse(gomock.Any(), gomock.Any()).
				Return(nil, errors.New("runtime down"))
		}

		t.Run("Should map the transport error onto an UnavailableError", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingPaymentTokenBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Get(context.Background(), network, asset)

			var target *apperrors.UnavailableError
			if assert.ErrorAs(t, err, &target) {
				assert.Equal(t, "runtime_unavailable", target.Code)
			}
		})
	})

	t.Run("Given the runtime answers 400", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingPaymentTokenTestingSuite) {
			suite.mockClient.EXPECT().
				GetInternalConfigPaymentTokensWithResponse(gomock.Any(), gomock.Any()).
				Return(&clients.GetInternalConfigPaymentTokensResponse{
					HTTPResponse: &http.Response{StatusCode: http.StatusBadRequest},
					Body:         []byte(`{"field":"asset","message":"must be a hex address"}`),
				}, nil)
		}

		t.Run("Should map the 400 onto a ValidationError", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingPaymentTokenBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Get(context.Background(), network, asset)

			var target *apperrors.ValidationError
			if assert.ErrorAs(t, err, &target) {
				assert.Equal(t, "asset", target.Field)
			}
		})
	})

	t.Run("Given the runtime answers 502", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingPaymentTokenTestingSuite) {
			suite.mockClient.EXPECT().
				GetInternalConfigPaymentTokensWithResponse(gomock.Any(), params).
				Return(&clients.GetInternalConfigPaymentTokensResponse{
					HTTPResponse: &http.Response{StatusCode: http.StatusBadGateway},
					Body:         []byte(`{"code":"chain_rpc_unavailable","message":"rpc down"}`),
				}, nil)
		}

		t.Run("Should return an UnavailableError", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingPaymentTokenBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Get(context.Background(), network, asset)

			var target *apperrors.UnavailableError
			assert.ErrorAs(t, err, &target)
		})
	})

	t.Run("Given the runtime returns the token", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingPaymentTokenTestingSuite) {
			suite.mockClient.EXPECT().
				GetInternalConfigPaymentTokensWithResponse(gomock.Any(), params).
				Return(&clients.GetInternalConfigPaymentTokensResponse{
					HTTPResponse: &http.Response{StatusCode: http.StatusOK},
					Body: []byte(
						`{"name":"USD Coin","symbol":"USDC","decimals":6,"assetTransferMethod":"eip3009"}`,
					),
				}, nil)
		}

		t.Run("Should decode the token payload", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingPaymentTokenBeforeEach(t)
			initSuite(suite)

			payload, err := suite.sut.Get(context.Background(), network, asset)

			assert.NoError(t, err)
			if assert.NotNil(t, payload) {
				assert.Equal(t, "USD Coin", payload.Name)
				assert.Equal(t, "USDC", payload.Symbol)
				assert.Equal(t, uint8(6), payload.Decimals)
				assert.Equal(t, "eip3009", payload.AssetTransferMethod)
			}
		})
	})
}
