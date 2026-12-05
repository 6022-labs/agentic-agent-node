package services_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_payment_http_x402/clients"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment_http_x402/services"
	"github.com/6022-labs/agentic-agent-node/src/common/x402"
	"github.com/stretchr/testify/assert"
)

type WhenVerifyingPaymentTestingSuite struct {
	sut    *services.X402FacilitatorRequester
	server *httptest.Server
}

func WhenVerifyingPaymentBeforeEach(t *testing.T, handler http.HandlerFunc) *WhenVerifyingPaymentTestingSuite {
	t.Helper()

	server := httptest.NewServer(handler)
	sut := services.NewX402FacilitatorRequester(
		clients.NewFacilitatorClientFactory(clients.NewFacilitatorClientFactoryParams{HTTPClient: http.DefaultClient}),
	)

	return &WhenVerifyingPaymentTestingSuite{sut: sut, server: server}
}

func WhenVerifyingPaymentAfterEach(suite *WhenVerifyingPaymentTestingSuite) {
	suite.server.Close()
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

// decodeFacilitatorRequest reads a sent body back into the x402 types the requester was given.
func decodeFacilitatorRequest(t *testing.T, body []byte) (*x402.PaymentPayload, *x402.PaymentRequirements) {
	t.Helper()

	var request struct {
		PaymentPayload      *x402.PaymentPayload      `json:"paymentPayload"`
		PaymentRequirements *x402.PaymentRequirements `json:"paymentRequirements"`
	}
	assert.NoError(t, json.Unmarshal(body, &request))
	return request.PaymentPayload, request.PaymentRequirements
}

func TestWhenVerifyingPayment(t *testing.T) {
	t.Parallel()

	t.Run("Given the facilitator call fails", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a transport error", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingPaymentBeforeEach(t, func(http.ResponseWriter, *http.Request) {})
			WhenVerifyingPaymentAfterEach(suite)

			payload, requirements := facilitatorTestPayload()
			resp, err := suite.sut.Verify(context.Background(), suite.server.URL, payload, requirements)

			assert.Nil(t, resp)
			assert.ErrorContains(t, err, "failed to send HTTP request")
		})
	})

	t.Run("Given the facilitator returns a non-2xx status", func(t *testing.T) {
		t.Parallel()

		handler := func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`boom`))
		}

		t.Run("Should return an error carrying the body", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingPaymentBeforeEach(t, handler)
			defer WhenVerifyingPaymentAfterEach(suite)

			payload, requirements := facilitatorTestPayload()
			resp, err := suite.sut.Verify(context.Background(), suite.server.URL, payload, requirements)

			assert.Nil(t, resp)
			assert.ErrorContains(t, err, "boom")
		})
	})

	t.Run("Given the facilitator returns malformed JSON", func(t *testing.T) {
		t.Parallel()

		handler := func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`{not-json`))
		}

		t.Run("Should return a decode error", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingPaymentBeforeEach(t, handler)
			defer WhenVerifyingPaymentAfterEach(suite)

			payload, requirements := facilitatorTestPayload()
			resp, err := suite.sut.Verify(context.Background(), suite.server.URL, payload, requirements)

			assert.Nil(t, resp)
			assert.ErrorContains(t, err, "failed to decode facilitator response")
		})
	})

	t.Run("Given the facilitator validates the payment", func(t *testing.T) {
		t.Parallel()

		type seenRequest struct {
			method string
			path   string
			body   []byte
		}

		// serve returns a handler that records the request for the Should to assert on.
		serve := func(seen *seenRequest) http.HandlerFunc {
			return func(w http.ResponseWriter, r *http.Request) {
				seen.method = r.Method
				seen.path = r.URL.Path
				seen.body, _ = io.ReadAll(r.Body)
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"isValid":true,"payer":"0x70997970C51812dc3A010C7d01b50e0d17dc79C8"}`))
			}
		}

		t.Run("Should POST to /verify", func(t *testing.T) {
			t.Parallel()

			seen := &seenRequest{}
			suite := WhenVerifyingPaymentBeforeEach(t, serve(seen))
			defer WhenVerifyingPaymentAfterEach(suite)

			payload, requirements := facilitatorTestPayload()
			_, err := suite.sut.Verify(context.Background(), suite.server.URL, payload, requirements)

			assert.NoError(t, err)
			assert.Equal(t, http.MethodPost, seen.method)
			assert.Equal(t, "/verify", seen.path)
		})

		t.Run("Should send the v2 envelope", func(t *testing.T) {
			t.Parallel()

			seen := &seenRequest{}
			suite := WhenVerifyingPaymentBeforeEach(t, serve(seen))
			defer WhenVerifyingPaymentAfterEach(suite)

			payload, requirements := facilitatorTestPayload()
			_, err := suite.sut.Verify(context.Background(), suite.server.URL, payload, requirements)

			assert.NoError(t, err)

			var envelope map[string]json.RawMessage
			assert.NoError(t, json.Unmarshal(seen.body, &envelope))
			assert.Equal(t, "2", string(envelope["x402Version"]))
			assert.Contains(t, string(envelope["paymentPayload"]), "eip155:80002")
			assert.Contains(t, string(envelope["paymentRequirements"]), "10000")
		})

		t.Run("Should send the payment and requirements unchanged", func(t *testing.T) {
			t.Parallel()

			seen := &seenRequest{}
			suite := WhenVerifyingPaymentBeforeEach(t, serve(seen))
			defer WhenVerifyingPaymentAfterEach(suite)

			payload, requirements := facilitatorTestPayload()
			payload.Extensions = map[string]any{"bazaar": map[string]any{"discoverable": true}}
			_, err := suite.sut.Verify(context.Background(), suite.server.URL, payload, requirements)

			assert.NoError(t, err)
			sentPayload, sentRequirements := decodeFacilitatorRequest(t, seen.body)
			assert.Equal(t, payload, sentPayload)
			assert.Equal(t, requirements, sentRequirements)
		})

		t.Run("Should decode the result", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingPaymentBeforeEach(t, serve(&seenRequest{}))
			defer WhenVerifyingPaymentAfterEach(suite)

			payload, requirements := facilitatorTestPayload()
			resp, err := suite.sut.Verify(context.Background(), suite.server.URL+"/", payload, requirements)

			assert.NoError(t, err)
			if assert.NotNil(t, resp) {
				assert.True(t, resp.IsValid)
				assert.Equal(t, "0x70997970C51812dc3A010C7d01b50e0d17dc79C8", resp.Payer)
			}
		})
	})

	t.Run("Given the facilitator answers 202 with no JSON content type", func(t *testing.T) {
		t.Parallel()

		handler := func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/plain")
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(`{"isValid":true}`))
		}

		t.Run("Should still decode the result", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingPaymentBeforeEach(t, handler)
			defer WhenVerifyingPaymentAfterEach(suite)

			payload, requirements := facilitatorTestPayload()
			resp, err := suite.sut.Verify(context.Background(), suite.server.URL, payload, requirements)

			assert.NoError(t, err)
			if assert.NotNil(t, resp) {
				assert.True(t, resp.IsValid)
			}
		})
	})

	t.Run("Given a permit2 payment", func(t *testing.T) {
		t.Parallel()

		var body []byte
		handler := func(w http.ResponseWriter, r *http.Request) {
			body, _ = io.ReadAll(r.Body)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"isValid":true}`))
		}

		t.Run("Should send its permit2 authorization unchanged", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingPaymentBeforeEach(t, handler)
			defer WhenVerifyingPaymentAfterEach(suite)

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
			_, err := suite.sut.Verify(context.Background(), suite.server.URL, payload, requirements)

			assert.NoError(t, err)
			sentPayload, _ := decodeFacilitatorRequest(t, body)
			assert.Equal(t, payload, sentPayload)
		})
	})

	t.Run("Given the facilitator rejects the payment", func(t *testing.T) {
		t.Parallel()

		handler := func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"isValid":false,"invalidReason":"insufficient_funds"}`))
		}

		t.Run("Should return the invalid reason without error", func(t *testing.T) {
			t.Parallel()

			suite := WhenVerifyingPaymentBeforeEach(t, handler)
			defer WhenVerifyingPaymentAfterEach(suite)

			payload, requirements := facilitatorTestPayload()
			resp, err := suite.sut.Verify(context.Background(), suite.server.URL, payload, requirements)

			assert.NoError(t, err)
			assert.False(t, resp.IsValid)
			assert.Equal(t, "insufficient_funds", resp.InvalidReason)
		})
	})
}
