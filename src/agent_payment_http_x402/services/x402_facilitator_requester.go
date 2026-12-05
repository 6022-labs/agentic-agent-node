package services

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/6022-labs/agentic-agent-node/src/agent_payment_http_x402/clients"
	"github.com/6022-labs/agentic-agent-node/src/common/x402"
	"github.com/samber/lo"
)

type X402FacilitatorRequester struct {
	facilitatorClientFactory clients.FacilitatorClientFactoryInterface
}

func NewX402FacilitatorRequester(
	facilitatorClientFactory clients.FacilitatorClientFactoryInterface,
) *X402FacilitatorRequester {
	return &X402FacilitatorRequester{facilitatorClientFactory: facilitatorClientFactory}
}

func (r *X402FacilitatorRequester) Verify(
	ctx context.Context,
	baseUrl string,
	payload *x402.PaymentPayload,
	requirements *x402.PaymentRequirements,
) (*x402.VerifyResponse, error) {
	client, err := r.facilitatorClientFactory.For(baseUrl)
	if err != nil {
		return nil, fmt.Errorf("failed to create facilitator client: %w", err)
	}
	httpResponse, err := client.PostVerify(ctx, clients.RequestsVerifyPaymentRequest{
		X402Version:         lo.ToPtr(x402.Version),
		PaymentPayload:      r.toPaymentPayload(payload),
		PaymentRequirements: r.toPaymentRequirements(requirements),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to send HTTP request: %w", err)
	}
	var verifyResponse clients.ResponsesVerifyPaymentResponse
	if err := r.decode(httpResponse, &verifyResponse); err != nil {
		return nil, err
	}

	return &x402.VerifyResponse{
		IsValid:       lo.FromPtr(verifyResponse.IsValid),
		InvalidReason: lo.FromPtr(verifyResponse.InvalidReason),
		Payer:         lo.FromPtr(verifyResponse.Payer),
	}, nil
}

func (r *X402FacilitatorRequester) Settle(
	ctx context.Context,
	baseUrl string,
	payload *x402.PaymentPayload,
	requirements *x402.PaymentRequirements,
) (*x402.SettleResponse, error) {
	client, err := r.facilitatorClientFactory.For(baseUrl)
	if err != nil {
		return nil, fmt.Errorf("failed to create facilitator client: %w", err)
	}
	httpResponse, err := client.PostSettle(ctx, clients.RequestsSettlePaymentRequest{
		X402Version:         lo.ToPtr(x402.Version),
		PaymentPayload:      r.toPaymentPayload(payload),
		PaymentRequirements: r.toPaymentRequirements(requirements),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to send HTTP request: %w", err)
	}
	var settleResponse clients.ResponsesSettlePaymentResponse
	if err := r.decode(httpResponse, &settleResponse); err != nil {
		return nil, err
	}

	return &x402.SettleResponse{
		Success:     lo.FromPtr(settleResponse.Success),
		ErrorReason: lo.FromPtr(settleResponse.ErrorReason),
		Transaction: lo.FromPtr(settleResponse.Transaction),
		Network:     lo.FromPtr(settleResponse.Network),
		Payer:       lo.FromPtr(settleResponse.Payer),
	}, nil
}

// decode reads any 2xx body: the generated parser only accepts a 200 typed as JSON and our error schemas.
func (r *X402FacilitatorRequester) decode(httpResponse *http.Response, out any) error {
	defer func() { _ = httpResponse.Body.Close() }()

	body, err := io.ReadAll(httpResponse.Body)
	if err != nil {
		return fmt.Errorf("failed to read facilitator response: %w", err)
	}
	if httpResponse.StatusCode < 200 || httpResponse.StatusCode >= 300 {
		return fmt.Errorf("facilitator returned %d (%s)", httpResponse.StatusCode, string(body))
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("failed to decode facilitator response: %w", err)
	}
	return nil
}

func (r *X402FacilitatorRequester) toPaymentPayload(payload *x402.PaymentPayload) *clients.RequestsPaymentPayload {
	if payload == nil {
		return nil
	}
	result := &clients.RequestsPaymentPayload{
		X402Version: lo.ToPtr(payload.X402Version),
		Accepted:    r.toPaymentRequirements(payload.Accepted),
		Payload:     r.toExactEvmPayload(&payload.Payload),
	}
	if len(payload.Extensions) != 0 {
		result.Extensions = &payload.Extensions
	}
	if payload.Resource != nil {
		result.Resource = &clients.RequestsResourceInfo{
			Url:         lo.ToPtr(payload.Resource.Url),
			Description: lo.EmptyableToPtr(payload.Resource.Description),
			MimeType:    lo.EmptyableToPtr(payload.Resource.MimeType),
		}
	}
	return result
}

func (r *X402FacilitatorRequester) toExactEvmPayload(payload *x402.ExactEvmPayload) *clients.RequestsExactEvmPayload {
	result := &clients.RequestsExactEvmPayload{Signature: lo.ToPtr(payload.Signature)}
	if authorization := payload.Eip3009Authorization; authorization != nil {
		result.Authorization = &clients.RequestsEip3009Authorization{
			From:        lo.ToPtr(authorization.From),
			To:          lo.ToPtr(authorization.To),
			Value:       lo.ToPtr(authorization.Value),
			ValidAfter:  lo.ToPtr(authorization.ValidAfter),
			ValidBefore: lo.ToPtr(authorization.ValidBefore),
			Nonce:       lo.ToPtr(authorization.Nonce),
		}
	}
	if authorization := payload.Permit2Authorization; authorization != nil {
		result.Permit2Authorization = &clients.RequestsPermit2Authorization{
			Permitted: &clients.RequestsPermit2TokenPermissions{
				Token:  lo.ToPtr(authorization.Permitted.Token),
				Amount: lo.ToPtr(authorization.Permitted.Amount),
			},
			From:     lo.ToPtr(authorization.From),
			Spender:  lo.ToPtr(authorization.Spender),
			Nonce:    lo.ToPtr(authorization.Nonce),
			Deadline: lo.ToPtr(authorization.Deadline),
			Witness: &clients.RequestsPermit2Witness{
				To:         lo.ToPtr(authorization.Witness.To),
				ValidAfter: lo.ToPtr(authorization.Witness.ValidAfter),
			},
		}
	}
	return result
}

func (r *X402FacilitatorRequester) toPaymentRequirements(
	requirements *x402.PaymentRequirements,
) *clients.RequestsPaymentRequirements {
	if requirements == nil {
		return nil
	}
	result := &clients.RequestsPaymentRequirements{
		Scheme:            lo.ToPtr(requirements.Scheme),
		Network:           lo.ToPtr(requirements.Network),
		Amount:            lo.ToPtr(requirements.Amount),
		Asset:             lo.ToPtr(requirements.Asset),
		PayTo:             lo.ToPtr(requirements.PayTo),
		MaxTimeoutSeconds: lo.ToPtr(requirements.MaxTimeoutSeconds),
	}
	if len(requirements.Extra) != 0 {
		result.Extra = &requirements.Extra
	}
	return result
}
