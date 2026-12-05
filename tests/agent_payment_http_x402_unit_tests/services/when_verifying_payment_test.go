package services_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_payment_http_x402/clients"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment_http_x402/services"
	"github.com/6022-labs/agentic-agent-node/src/common/x402"
	clients_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_payment_http_x402_mocks/clients_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

const facilitatorUrl = "https://facilitator.example"

type WhenVerifyingPaymentTestingSuite struct {
	sut *services.X402FacilitatorRequester

	mockFacilitatorClientFactory *clients_mocks.MockFacilitatorClientFactoryInterface
	mockClient                   *clients_mocks.MockClientInterface
}

func WhenVerifyingPaymentBeforeEach(t *testing.T) *WhenVerifyingPaymentTestingSuite {
	mockController := gomock.NewController(t)

	mockFacilitatorClientFactory := clients_mocks.NewMockFacilitatorClientFactoryInterface(mockController)
	mockClient := clients_mocks.NewMockClientInterface(mockController)

	return &WhenVerifyingPaymentTestingSuite{
		sut:                          services.NewX402FacilitatorRequester(mockFacilitatorClientFactory),
		mockFacilitatorClientFactory: mockFacilitatorClientFactory,
		mockClient:                   mockClient,
	}
}

// facilitatorAnswers makes the facilitator answer any /verify request with status and body.
func (suite *WhenVerifyingPaymentTestingSuite) facilitatorAnswers(status int, body string) {
	suite.mockFacilitatorClientFactory.EXPECT().For(gomock.Any()).Return(suite.mockClient, nil)
	suite.mockClient.EXPECT().PostVerify(gomock.Any(), gomock.Any()).Return(facilitatorResponse(status, body), nil)
}

func facilitatorTestPayload() (*x402.PaymentPayload, *x402.PaymentRequirements) {
	payload := &x402.PaymentPayload{
		X402Version: x402.Version,
		Payload: x402.ExactEvmPayload{
			Signature: "0xsignature",
			Eip3009Authorization: &x402.Eip3009Authorization{
				From:        "0x70997970C51812dc3A010C7d01b50e0d17dc79C8",
				To:          "0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266",
				Value:       "10000",
				ValidAfter:  "0",
				ValidBefore: "9999999999",
				Nonce:       "0x0000000000000000000000000000000000000000000000000000000000000001",
			},
		},
	}
	requirements := &x402.PaymentRequirements{
		Scheme:            x402.SchemeExact,
		Network:           "eip155:80002",
		Amount:            "10000",
		Asset:             "0x41E94Eb019C0762f9Bfcf9Fb1E58725BfB0e7582",
		PayTo:             "0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266",
		MaxTimeoutSeconds: 60,
	}
	payload.Accepted = requirements
	return payload, requirements
}

func facilitatorResponse(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}
}

// carriesPayment reports whether a facilitator request is a v2 envelope holding the payment and requirements as given.
func carriesPayment(request any, payload *x402.PaymentPayload, requirements *x402.PaymentRequirements) bool {
	encoded, err := json.Marshal(request)
	if err != nil {
		return false
	}

	var sent struct {
		X402Version         int                       `json:"x402Version"`
		PaymentPayload      *x402.PaymentPayload      `json:"paymentPayload"`
		PaymentRequirements *x402.PaymentRequirements `json:"paymentRequirements"`
	}
	if err := json.Unmarshal(encoded, &sent); err != nil {
		return false
	}

	return sent.X402Version == 2 &&
		assert.ObjectsAreEqual(payload, sent.PaymentPayload) &&
		assert.ObjectsAreEqual(requirements, sent.PaymentRequirements)
}

func TestWhenVerifyingPayment(t *testing.T) {
	t.Parallel()

	t.Run("Given the facilitator client cannot be built", func(t *testing.T) {
		t.Parallel()

		payload, requirements := facilitatorTestPayload()

		initSuite := func(suite *WhenVerifyingPaymentTestingSuite) {
			suite.mockFacilitatorClientFactory.EXPECT().For(gomock.Any()).Return(nil, errors.New("bad url"))
		}

		t.Run("Should return a client creation error", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingPaymentBeforeEach(t)
			initSuite(suite)

			resp, err := suite.sut.Verify(context.Background(), facilitatorUrl, payload, requirements)

			assert.Nil(t, resp)
			assert.ErrorContains(t, err, "failed to create facilitator client")
		})
	})

	t.Run("Given the facilitator call fails", func(t *testing.T) {
		t.Parallel()

		payload, requirements := facilitatorTestPayload()

		initSuite := func(suite *WhenVerifyingPaymentTestingSuite) {
			suite.mockFacilitatorClientFactory.EXPECT().For(gomock.Any()).Return(suite.mockClient, nil)
			suite.mockClient.EXPECT().
				PostVerify(gomock.Any(), gomock.Any()).
				Return(nil, errors.New("connection refused"))
		}

		t.Run("Should return a transport error", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingPaymentBeforeEach(t)
			initSuite(suite)

			resp, err := suite.sut.Verify(context.Background(), facilitatorUrl, payload, requirements)

			assert.Nil(t, resp)
			assert.ErrorContains(t, err, "failed to send HTTP request")
		})
	})

	t.Run("Given the facilitator returns a non-2xx status", func(t *testing.T) {
		t.Parallel()

		payload, requirements := facilitatorTestPayload()

		initSuite := func(suite *WhenVerifyingPaymentTestingSuite) {
			suite.facilitatorAnswers(http.StatusInternalServerError, `boom`)
		}

		t.Run("Should return an error carrying the body", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingPaymentBeforeEach(t)
			initSuite(suite)

			resp, err := suite.sut.Verify(context.Background(), facilitatorUrl, payload, requirements)

			assert.Nil(t, resp)
			assert.ErrorContains(t, err, "boom")
		})
	})

	t.Run("Given the facilitator returns malformed JSON", func(t *testing.T) {
		t.Parallel()

		payload, requirements := facilitatorTestPayload()

		initSuite := func(suite *WhenVerifyingPaymentTestingSuite) {
			suite.facilitatorAnswers(http.StatusOK, `{not-json`)
		}

		t.Run("Should return a decode error", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingPaymentBeforeEach(t)
			initSuite(suite)

			resp, err := suite.sut.Verify(context.Background(), facilitatorUrl, payload, requirements)

			assert.Nil(t, resp)
			assert.ErrorContains(t, err, "failed to decode facilitator response")
		})
	})

	t.Run("Given the facilitator answers 202", func(t *testing.T) {
		t.Parallel()

		payload, requirements := facilitatorTestPayload()

		initSuite := func(suite *WhenVerifyingPaymentTestingSuite) {
			suite.facilitatorAnswers(http.StatusAccepted, `{"isValid":true}`)
		}

		t.Run("Should still decode the result", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingPaymentBeforeEach(t)
			initSuite(suite)

			resp, err := suite.sut.Verify(context.Background(), facilitatorUrl, payload, requirements)

			assert.NoError(t, err)
			if assert.NotNil(t, resp) {
				assert.True(t, resp.IsValid)
			}
		})
	})

	t.Run("Given the facilitator rejects the payment", func(t *testing.T) {
		t.Parallel()

		payload, requirements := facilitatorTestPayload()

		initSuite := func(suite *WhenVerifyingPaymentTestingSuite) {
			suite.facilitatorAnswers(http.StatusOK, `{"isValid":false,"invalidReason":"insufficient_funds"}`)
		}

		t.Run("Should return the invalid reason without error", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingPaymentBeforeEach(t)
			initSuite(suite)

			resp, err := suite.sut.Verify(context.Background(), facilitatorUrl, payload, requirements)

			assert.NoError(t, err)
			if assert.NotNil(t, resp) {
				assert.False(t, resp.IsValid)
				assert.Equal(t, "insufficient_funds", resp.InvalidReason)
			}
		})
	})

	t.Run("Given a permit2 payment", func(t *testing.T) {
		t.Parallel()

		payload, requirements := facilitatorTestPayload()
		payload.Payload = x402.ExactEvmPayload{
			Signature: "0xsignature",
			Permit2Authorization: &x402.Permit2Authorization{
				Permitted: x402.Permit2TokenPermissions{
					Token:  "0x41E94Eb019C0762f9Bfcf9Fb1E58725BfB0e7582",
					Amount: "10000",
				},
				From:     "0x70997970C51812dc3A010C7d01b50e0d17dc79C8",
				Spender:  "0x402085c248EeA27D92E8b30b2C58ed07f9E20001",
				Nonce:    "42",
				Deadline: "9999999999",
				Witness: x402.Permit2Witness{
					To:         "0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266",
					ValidAfter: "0",
				},
			},
		}

		initSuite := func(suite *WhenVerifyingPaymentTestingSuite) {
			suite.mockFacilitatorClientFactory.EXPECT().For(gomock.Any()).Return(suite.mockClient, nil)
			suite.mockClient.EXPECT().
				PostVerify(gomock.Any(), gomock.Cond(func(request clients.PostVerifyJSONRequestBody) bool {
					return carriesPayment(request, payload, requirements)
				})).
				Return(facilitatorResponse(http.StatusOK, `{"isValid":true}`), nil)
		}

		t.Run("Should send its permit2 authorization unchanged", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingPaymentBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Verify(context.Background(), facilitatorUrl, payload, requirements)

			assert.NoError(t, err)
		})
	})

	t.Run("Given the facilitator validates the payment", func(t *testing.T) {
		t.Parallel()

		payload, requirements := facilitatorTestPayload()
		payload.Extensions = map[string]any{"bazaar": map[string]any{"discoverable": true}}

		initSuite := func(suite *WhenVerifyingPaymentTestingSuite) {
			suite.mockFacilitatorClientFactory.EXPECT().For(facilitatorUrl).Return(suite.mockClient, nil)
			suite.mockClient.EXPECT().
				PostVerify(gomock.Any(), gomock.Cond(func(request clients.PostVerifyJSONRequestBody) bool {
					return carriesPayment(request, payload, requirements)
				})).
				Return(facilitatorResponse(
					http.StatusOK,
					`{"isValid":true,"payer":"0x70997970C51812dc3A010C7d01b50e0d17dc79C8"}`,
				), nil)
		}

		t.Run("Should send the payment and requirements unchanged in a v2 envelope", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingPaymentBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Verify(context.Background(), facilitatorUrl, payload, requirements)

			assert.NoError(t, err)
		})

		t.Run("Should decode the result", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingPaymentBeforeEach(t)
			initSuite(suite)

			resp, err := suite.sut.Verify(context.Background(), facilitatorUrl, payload, requirements)

			assert.NoError(t, err)
			if assert.NotNil(t, resp) {
				assert.True(t, resp.IsValid)
				assert.Equal(t, "0x70997970C51812dc3A010C7d01b50e0d17dc79C8", resp.Payer)
			}
		})
	})
}
