package models

// ExternalPaymentTokenPayload mirrors the runtime's ERC-20 metadata response.
type ExternalPaymentTokenPayload struct {
	Name                string `json:"name"`
	Symbol              string `json:"symbol"`
	Decimals            uint8  `json:"decimals"`
	AssetTransferMethod string `json:"assetTransferMethod"`
}
