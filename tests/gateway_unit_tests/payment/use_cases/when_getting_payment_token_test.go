package use_cases_test

import (
	"context"
	"testing"

	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/models"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases/requests"
	interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/gateway_mocks/payment_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenGettingPaymentTokenTestingSuite struct {
	sut *use_cases.GetPaymentToken

	mockPaymentTokenClient *interfaces_mocks.MockPaymentTokenClientInterface
}

func WhenGettingPaymentTokenBeforeEach(t *testing.T) *WhenGettingPaymentTokenTestingSuite {
	mockController := gomock.NewController(t)

	mockPaymentTokenClient := interfaces_mocks.NewMockPaymentTokenClientInterface(mockController)

	return &WhenGettingPaymentTokenTestingSuite{
		sut: use_cases.NewGetPaymentToken(mockPaymentTokenClient),

		mockPaymentTokenClient: mockPaymentTokenClient,
	}
}

func TestWhenGettingPaymentToken(t *testing.T) {
	t.Parallel()

	const network = "eip155:80002"
	const asset = "0x41e94eb019c0762f9bfcf9fb1e58725bfb0e7582"

	t.Run("Given the runtime call fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingPaymentTokenTestingSuite) {
			suite.mockPaymentTokenClient.EXPECT().Get(gomock.Any(), network, asset).
				Return(nil, apperrors.NewUnavailableError("runtime_unavailable", "runtime down", nil))
		}

		t.Run("Should surface the UnavailableError unchanged", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingPaymentTokenBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(
				context.Background(),
				&requests.GetPaymentTokenRequest{Network: network, Asset: asset},
			)

			var unavailableErr *apperrors.UnavailableError
			if assert.ErrorAs(t, err, &unavailableErr) {
				assert.Equal(t, "runtime_unavailable", unavailableErr.Code)
			}
		})
	})

	t.Run("Given the runtime answers 400", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingPaymentTokenTestingSuite) {
			suite.mockPaymentTokenClient.EXPECT().Get(gomock.Any(), network, asset).
				Return(nil, apperrors.NewValidationError("asset", "must be a hex address"))
		}

		t.Run("Should surface the ValidationError unchanged", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingPaymentTokenBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(
				context.Background(),
				&requests.GetPaymentTokenRequest{Network: network, Asset: asset},
			)

			var validationErr *apperrors.ValidationError
			if assert.ErrorAs(t, err, &validationErr) {
				assert.Equal(t, "asset", validationErr.Field)
			}
		})
	})

	t.Run("Given the runtime returns the token", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingPaymentTokenTestingSuite) {
			suite.mockPaymentTokenClient.EXPECT().Get(gomock.Any(), network, asset).
				Return(&models.ExternalPaymentTokenPayload{
					Name:                "USD Coin",
					Symbol:              "USDC",
					Decimals:            6,
					AssetTransferMethod: "eip3009",
				}, nil)
		}

		t.Run("Should return the token on the wire", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingPaymentTokenBeforeEach(t)
			initSuite(suite)

			resp, err := suite.sut.Execute(
				context.Background(),
				&requests.GetPaymentTokenRequest{Network: network, Asset: asset},
			)

			assert.NoError(t, err)
			assert.Equal(t, "USD Coin", resp.Name)
			assert.Equal(t, "USDC", resp.Symbol)
			assert.Equal(t, uint8(6), resp.Decimals)
			assert.Equal(t, "eip3009", resp.AssetTransferMethod)
		})
	})
}
