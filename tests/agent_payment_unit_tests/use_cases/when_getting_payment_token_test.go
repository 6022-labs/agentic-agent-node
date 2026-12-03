package use_cases_test

import (
	"context"
	"strings"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_payment/models/enums"
	payment_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_payment/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment/use_cases/requests"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	runtime_common_settings "github.com/6022-labs/agentic-agent-node/src/runtime_common/settings"
	payment_interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_payment_mocks/services_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenGettingPaymentTokenTestingSuite struct {
	sut *use_cases.GetPaymentToken

	mockErc20Requester *payment_interfaces_mocks.MockErc20RequesterInterface
}

func WhenGettingPaymentTokenBeforeEach(t *testing.T) *WhenGettingPaymentTokenTestingSuite {
	mockController := gomock.NewController(t)

	evmChainsSettings := &runtime_common_settings.EvmChainsSettings{
		"80002": {ChainId: "80002", HttpUrl: "http://localhost:8545"},
	}
	mockErc20Requester := payment_interfaces_mocks.NewMockErc20RequesterInterface(mockController)

	return &WhenGettingPaymentTokenTestingSuite{
		sut: use_cases.NewGetPaymentToken(evmChainsSettings, mockErc20Requester),

		mockErc20Requester: mockErc20Requester,
	}
}

func TestWhenGettingPaymentToken(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	generateGetPaymentTokenRequest := func() *requests.GetPaymentTokenRequest {
		return &requests.GetPaymentTokenRequest{
			Network: "eip155:80002",
			Asset:   common_tests.RandomEthAddress().Hex(),
		}
	}

	t.Run("Given an invalid request", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error without touching dependencies", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingPaymentTokenBeforeEach(t)
			request := generateGetPaymentTokenRequest()
			request.Asset = "0xnope"

			resp, err := suite.sut.Execute(ctx, request)

			assert.Nil(t, resp)
			var validationErr *apperrors.ValidationError
			assert.ErrorAs(t, err, &validationErr)
		})
	})

	t.Run("Given a chain the node has no RPC for", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error on the network field", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingPaymentTokenBeforeEach(t)
			request := generateGetPaymentTokenRequest()
			request.Network = "eip155:1"

			resp, err := suite.sut.Execute(ctx, request)

			assert.Nil(t, resp)
			var validationErr *apperrors.ValidationError
			if assert.ErrorAs(t, err, &validationErr) {
				assert.Equal(t, "network", validationErr.Field)
			}
		})
	})

	t.Run("Given the chain read fails", func(t *testing.T) {
		t.Parallel()

		rpcErr := apperrors.NewUnavailableError(
			"chain_rpc_unavailable",
			"the chain RPC failed while probing the token",
			assert.AnError,
		)
		initSuite := func(suite *WhenGettingPaymentTokenTestingSuite) {
			suite.mockErc20Requester.EXPECT().
				TokenOf(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(nil, rpcErr).
				Times(1)
		}

		t.Run("Should return the UnavailableError unchanged", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingPaymentTokenBeforeEach(t)
			initSuite(suite)

			resp, err := suite.sut.Execute(ctx, generateGetPaymentTokenRequest())

			assert.Nil(t, resp)
			assert.Equal(t, rpcErr, err)
		})
	})

	t.Run("Given the asset is not an ERC-20 contract", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingPaymentTokenTestingSuite) {
			suite.mockErc20Requester.EXPECT().
				TokenOf(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(nil, assert.AnError).
				Times(1)
		}

		t.Run("Should return a validation error on the asset field", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingPaymentTokenBeforeEach(t)
			initSuite(suite)

			resp, err := suite.sut.Execute(ctx, generateGetPaymentTokenRequest())

			assert.Nil(t, resp)
			var validationErr *apperrors.ValidationError
			if assert.ErrorAs(t, err, &validationErr) {
				assert.Equal(t, "asset", validationErr.Field)
				assert.Equal(t, assert.AnError.Error(), validationErr.Message)
			}
		})
	})

	t.Run("Given an ERC-20 at the asset", func(t *testing.T) {
		t.Parallel()

		asset := common_tests.RandomEthAddress().Hex()
		initSuite := func(suite *WhenGettingPaymentTokenTestingSuite) {
			suite.mockErc20Requester.EXPECT().
				TokenOf(gomock.Any(), "80002", strings.ToLower(asset)).
				Return(&payment_interfaces.Erc20Token{
					Name:                "USD Coin",
					Symbol:              "USDC",
					Decimals:            6,
					AssetTransferMethod: enums.AssetTransferMethodEip3009,
					Eip712Name:          "USD Coin",
					Eip712Version:       "2",
				}, nil).
				Times(1)
		}

		t.Run("Should return its name, symbol, decimals and transfer method", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingPaymentTokenBeforeEach(t)
			initSuite(suite)
			request := generateGetPaymentTokenRequest()
			request.Asset = asset

			resp, err := suite.sut.Execute(ctx, request)

			assert.NoError(t, err)
			assert.Equal(t, "USD Coin", resp.Name)
			assert.Equal(t, "USDC", resp.Symbol)
			assert.Equal(t, uint8(6), resp.Decimals)
			assert.Equal(t, enums.AssetTransferMethodEip3009, resp.AssetTransferMethod)
		})
	})
}
