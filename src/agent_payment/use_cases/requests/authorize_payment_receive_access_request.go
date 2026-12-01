package requests

import (
	"strings"

	"github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/helpers"
)

// AuthorizePaymentReceiveAccessRequest carries whichever credential the caller presented; all may be absent.
type AuthorizePaymentReceiveAccessRequest struct {
	// Address is a caller the gateway already proved; it grants free access only.
	Address string `json:"address,omitempty"`
	// AddressProof is set when a single-use proof proved Address; the free access it grants is claimed once.
	AddressProof     *PaymentReceiveAddressProofRequest `json:"addressProof,omitempty"`
	PaymentSignature string                             `json:"paymentSignature,omitempty"`
}

func (r *AuthorizePaymentReceiveAccessRequest) ValidateAndSanitize() error {
	r.Address = strings.TrimSpace(r.Address)
	r.PaymentSignature = strings.TrimSpace(r.PaymentSignature)

	if len(r.Address) != 0 && !helpers.IsEthAddress(r.Address) {
		return errors.NewValidationError("address", "must be a 0x-prefixed address")
	}
	if r.AddressProof == nil {
		return nil
	}
	if len(r.Address) == 0 {
		return errors.NewValidationError("address", "is required with addressProof")
	}
	return r.AddressProof.ValidateAndSanitize()
}
