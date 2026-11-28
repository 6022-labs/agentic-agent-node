package x402_test

import (
	"encoding/base64"
	"encoding/json"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/common/x402"
	"github.com/stretchr/testify/assert"
)

func TestWhenDecodingPaymentPayload(t *testing.T) {
	t.Parallel()

	t.Run("Given the header is not base64", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return an error", func(t *testing.T) {
			t.Parallel()

			payload, err := x402.DecodePaymentPayload("not-base64!!")

			assert.Nil(t, payload)
			assert.ErrorContains(t, err, "not valid base64")
		})
	})

	t.Run("Given the header is not JSON", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return an error", func(t *testing.T) {
			t.Parallel()

			header := base64.StdEncoding.EncodeToString([]byte("{not-json"))
			payload, err := x402.DecodePaymentPayload(header)

			assert.Nil(t, payload)
			assert.ErrorContains(t, err, "not valid JSON")
		})
	})

	t.Run("Given an unsupported x402 version", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return an error", func(t *testing.T) {
			t.Parallel()

			header, err := x402.EncodeBase64Json(&x402.PaymentPayload{X402Version: 1})
			assert.NoError(t, err)

			payload, err := x402.DecodePaymentPayload(header)

			assert.Nil(t, payload)
			assert.ErrorContains(t, err, "unsupported x402 version")
		})
	})

	t.Run("Given a payload with no accepted requirements", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return an error", func(t *testing.T) {
			t.Parallel()

			raw := `{"x402Version":2,"scheme":"exact","network":"eip155:8453","payload":{"signature":"0xsignature"}}`

			payload, err := x402.DecodePaymentPayload(base64.StdEncoding.EncodeToString([]byte(raw)))

			assert.Error(t, err)
			assert.Nil(t, payload)
		})
	})

	t.Run("Given a valid v2 payment header", func(t *testing.T) {
		t.Parallel()

		t.Run("Should round-trip through encode and decode", func(t *testing.T) {
			t.Parallel()

			header, err := x402.EncodeBase64Json(&x402.PaymentPayload{
				X402Version: x402.Version,
				Accepted:    &x402.PaymentRequirements{Scheme: x402.SchemeExact, Network: "eip155:80002"},
				Payload: x402.ExactEvmPayload{
					Signature: "0xsignature",
					Eip3009Authorization: &x402.Eip3009Authorization{
						From:  "0x70997970C51812dc3A010C7d01b50e0d17dc79C8",
						To:    "0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266",
						Value: "10000",
					},
				},
			})
			assert.NoError(t, err)

			payload, err := x402.DecodePaymentPayload(header)

			assert.NoError(t, err)
			assert.Equal(t, x402.SchemeExact, payload.Accepted.Scheme)
			assert.Equal(t, "eip155:80002", payload.Accepted.Network)
			assert.Equal(t, "10000", payload.Payload.Eip3009Authorization.Value)
		})
	})

	t.Run("Given a payload shaped as the x402 v2 spec writes it", func(t *testing.T) {
		t.Parallel()

		raw := `{"x402Version":2,` +
			`"resource":{"url":"https://agent.example/a2a","mimeType":"application/json"},` +
			`"accepted":{"scheme":"exact","network":"eip155:8453","amount":"10000",` +
			`"asset":"0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913","payTo":"0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266",` +
			`"maxTimeoutSeconds":60,"extra":{"name":"USD Coin","version":"2"}},` +
			`"payload":{"signature":"0xsignature","authorization":{"from":"0x70997970C51812dc3A010C7d01b50e0d17dc79C8",` +
			`"to":"0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266","value":"10000","validAfter":"0","validBefore":"1800000000",` +
			`"nonce":"0xab"}},` +
			`"extensions":{"bazaar":{"info":{}}}}`
		header := base64.StdEncoding.EncodeToString([]byte(raw))

		t.Run("Should keep the accepted requirements, resource and extensions", func(t *testing.T) {
			t.Parallel()

			payload, err := x402.DecodePaymentPayload(header)

			assert.NoError(t, err)
			if assert.NotNil(t, payload.Accepted) {
				assert.Equal(t, "10000", payload.Accepted.Amount)
				assert.Equal(t, 60, payload.Accepted.MaxTimeoutSeconds)
				assert.Equal(t, "USD Coin", payload.Accepted.Extra["name"])
			}
			if assert.NotNil(t, payload.Resource) {
				assert.Equal(t, "https://agent.example/a2a", payload.Resource.Url)
			}
			assert.Contains(t, payload.Extensions, "bazaar")
		})

		t.Run("Should re-encode the same fields for the facilitator", func(t *testing.T) {
			t.Parallel()

			payload, err := x402.DecodePaymentPayload(header)
			assert.NoError(t, err)

			reencoded, err := json.Marshal(payload)

			assert.NoError(t, err)
			assert.JSONEq(t, raw, string(reencoded))
		})
	})
}
