package requests

// GetPaymentTokenRequest names an ERC-20 by CAIP-2 network and address; the runtime validates both.
type GetPaymentTokenRequest struct {
	Network string `query:"network" form:"network" json:"network" binding:"required"`
	Asset   string `query:"asset"   form:"asset"   json:"asset"   binding:"required"`
}
