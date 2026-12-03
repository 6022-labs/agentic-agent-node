package responses

import "github.com/6022-labs/agentic-agent-node/src/gateway/payment/models"

// PaymentTokenResponse is what an ERC-20 says about itself, read through the node's RPC.
type PaymentTokenResponse struct {
	Name                string `json:"name"`
	Symbol              string `json:"symbol"`
	Decimals            uint8  `json:"decimals"`
	AssetTransferMethod string `json:"assetTransferMethod" enums:"eip3009,permit2"`
}

func ToPaymentTokenResponse(payload *models.ExternalPaymentTokenPayload) *PaymentTokenResponse {
	return &PaymentTokenResponse{
		Name:                payload.Name,
		Symbol:              payload.Symbol,
		Decimals:            payload.Decimals,
		AssetTransferMethod: payload.AssetTransferMethod,
	}
}
