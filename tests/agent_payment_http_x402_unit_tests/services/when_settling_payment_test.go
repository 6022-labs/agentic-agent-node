package services_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_payment_http_x402/clients"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment_http_x402/services"
	clients_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_payment_http_x402_mocks/clients_mocks"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenSettlingPaymentTestingSuite struct {
	sut *services.X402FacilitatorRequester

	mockFacilitatorClientFactory *clients_mocks.MockFacilitatorClientFactoryInterface
	mockClient                   *clients_mocks.MockClientInterface
}

func WhenSettlingPaymentBeforeEach(t *testing.T) *WhenSettlingPaymentTestingSuite {
	mockController := gomock.NewController(t)

	mockFacilitatorClientFactory := clients_mocks.NewMockFacilitatorClientFactoryInterface(mockController)
	mockClient := clients_mocks.NewMockClientInterface(mockController)

	return &WhenSettlingPaymentTestingSuite{
		sut:                          services.NewX402FacilitatorRequester(mockFacilitatorClientFactory),
		mockFacilitatorClientFactory: mockFacilitatorClientFactory,
		mockClient:                   mockClient,
	}
}

// facilitatorAnswers makes the facilitator answer any /settle request with status and body.
func (suite *WhenSettlingPaymentTestingSuite) facilitatorAnswers(status int, body string) {
	suite.mockFacilitatorClientFactory.EXPECT().For(gomock.Any()).Return(suite.mockClient, nil)
	suite.mockClient.EXPECT().PostSettle(gomock.Any(), gomock.Any()).Return(facilitatorResponse(status, body), nil)
}

func TestWhenSettlingPayment(t *testing.T) {
	t.Parallel()

	t.Run("Given the facilitator client cannot be built", func(t *testing.T) {
		t.Parallel()

		payload, requirements := facilitatorTestPayload()

		initSuite := func(suite *WhenSettlingPaymentTestingSuite) {
			suite.mockFacilitatorClientFactory.EXPECT().For(gomock.Any()).Return(nil, errors.New("bad url"))
		}

		t.Run("Should return a client creation error", func(t *testing.T) {
			t.Parallel()

			suite := WhenSettlingPaymentBeforeEach(t)
			initSuite(suite)

			resp, err := suite.sut.Settle(context.Background(), facilitatorUrl, payload, requirements)

			assert.Nil(t, resp)
			assert.ErrorContains(t, err, "failed to create facilitator client")
		})
	})

	t.Run("Given the facilitator call fails", func(t *testing.T) {
		t.Parallel()

		payload, requirements := facilitatorTestPayload()

		initSuite := func(suite *WhenSettlingPaymentTestingSuite) {
			suite.mockFacilitatorClientFactory.EXPECT().For(gomock.Any()).Return(suite.mockClient, nil)
			suite.mockClient.EXPECT().
				PostSettle(gomock.Any(), gomock.Any()).
				Return(nil, errors.New("connection refused"))
		}

		t.Run("Should return a transport error", func(t *testing.T) {
			t.Parallel()

			suite := WhenSettlingPaymentBeforeEach(t)
			initSuite(suite)

			resp, err := suite.sut.Settle(context.Background(), facilitatorUrl, payload, requirements)

			assert.Nil(t, resp)
			assert.ErrorContains(t, err, "failed to send HTTP request")
		})
	})

	t.Run("Given the facilitator returns a non-2xx status", func(t *testing.T) {
		t.Parallel()

		payload, requirements := facilitatorTestPayload()

		initSuite := func(suite *WhenSettlingPaymentTestingSuite) {
			suite.facilitatorAnswers(http.StatusInternalServerError, `boom`)
		}

		t.Run("Should return an error carrying the body", func(t *testing.T) {
			t.Parallel()

			suite := WhenSettlingPaymentBeforeEach(t)
			initSuite(suite)

			resp, err := suite.sut.Settle(context.Background(), facilitatorUrl, payload, requirements)

			assert.Nil(t, resp)
			assert.ErrorContains(t, err, "boom")
		})
	})

	t.Run("Given the facilitator returns malformed JSON", func(t *testing.T) {
		t.Parallel()

		payload, requirements := facilitatorTestPayload()

		initSuite := func(suite *WhenSettlingPaymentTestingSuite) {
			suite.facilitatorAnswers(http.StatusOK, `{not-json`)
		}

		t.Run("Should return a decode error", func(t *testing.T) {
			t.Parallel()

			suite := WhenSettlingPaymentBeforeEach(t)
			initSuite(suite)

			resp, err := suite.sut.Settle(context.Background(), facilitatorUrl, payload, requirements)

			assert.Nil(t, resp)
			assert.ErrorContains(t, err, "failed to decode facilitator response")
		})
	})

	t.Run("Given the settlement fails on-chain", func(t *testing.T) {
		t.Parallel()

		payload, requirements := facilitatorTestPayload()

		initSuite := func(suite *WhenSettlingPaymentTestingSuite) {
			suite.facilitatorAnswers(http.StatusOK, `{"success":false,"errorReason":"insufficient_funds"}`)
		}

		t.Run("Should return the failure without error", func(t *testing.T) {
			t.Parallel()

			suite := WhenSettlingPaymentBeforeEach(t)
			initSuite(suite)

			resp, err := suite.sut.Settle(context.Background(), facilitatorUrl, payload, requirements)

			assert.NoError(t, err)
			if assert.NotNil(t, resp) {
				assert.False(t, resp.Success)
				assert.Equal(t, "insufficient_funds", resp.ErrorReason)
			}
		})
	})

	t.Run("Given the facilitator settles the payment", func(t *testing.T) {
		t.Parallel()

		payload, requirements := facilitatorTestPayload()
		payer := common_tests.RandomEthAddress().Hex()

		initSuite := func(suite *WhenSettlingPaymentTestingSuite) {
			suite.mockFacilitatorClientFactory.EXPECT().For(facilitatorUrl).Return(suite.mockClient, nil)
			suite.mockClient.EXPECT().
				PostSettle(gomock.Any(), gomock.Cond(func(request clients.PostSettleJSONRequestBody) bool {
					return carriesPayment(request, payload, requirements)
				})).
				Return(facilitatorResponse(
					http.StatusOK,
					`{"success":true,"transaction":"0xtxhash","network":"eip155:80002",`+
						`"payer":"`+payer+`"}`,
				), nil)
		}

		t.Run("Should send the payment and requirements unchanged in a v2 envelope", func(t *testing.T) {
			t.Parallel()

			suite := WhenSettlingPaymentBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Settle(context.Background(), facilitatorUrl, payload, requirements)

			assert.NoError(t, err)
		})

		t.Run("Should decode the transaction", func(t *testing.T) {
			t.Parallel()

			suite := WhenSettlingPaymentBeforeEach(t)
			initSuite(suite)

			resp, err := suite.sut.Settle(context.Background(), facilitatorUrl, payload, requirements)

			assert.NoError(t, err)
			if assert.NotNil(t, resp) {
				assert.True(t, resp.Success)
				assert.Equal(t, "0xtxhash", resp.Transaction)
				assert.Equal(t, "eip155:80002", resp.Network)
				assert.Equal(t, payer, resp.Payer)
			}
		})
	})
}
