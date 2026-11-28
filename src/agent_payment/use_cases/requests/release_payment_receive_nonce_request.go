package requests

import (
	"strings"

	"github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/helpers"
)

// ReleasePaymentReceiveNonceRequest names a nonce an earlier authorization claimed.
type ReleasePaymentReceiveNonceRequest struct {
	Payer string `json:"payer"`
	Nonce string `json:"nonce"`
}

func (r *ReleasePaymentReceiveNonceRequest) ValidateAndSanitize() error {
	r.Payer = strings.ToLower(strings.TrimSpace(r.Payer))
	r.Nonce = strings.TrimSpace(r.Nonce)

	if !helpers.IsEthAddress(r.Payer) {
		return errors.NewValidationError("payer", "must be a 0x-prefixed address")
	}
	if len(r.Nonce) == 0 {
		return errors.NewValidationError("nonce", "must not be empty")
	}
	return nil
}
