package requests

import (
	"regexp"
	"strings"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/common/errors"
)

// addressProofNoncePattern bounds a proof's nonce by the payment_receive_nonces column it is claimed in.
var addressProofNoncePattern = regexp.MustCompile(`^[A-Za-z0-9:_-]{1,78}$`)

// PaymentReceiveAddressProofRequest is the single-use proof that proved the caller's address.
type PaymentReceiveAddressProofRequest struct {
	Nonce     string     `json:"nonce"`
	ExpiresAt *time.Time `json:"expiresAt"`
}

func (p *PaymentReceiveAddressProofRequest) ValidateAndSanitize() error {
	p.Nonce = strings.TrimSpace(p.Nonce)

	if !addressProofNoncePattern.MatchString(p.Nonce) {
		return errors.NewValidationError("addressProof.nonce", "must be 1 to 78 characters of [A-Za-z0-9:_-]")
	}
	if p.ExpiresAt == nil || p.ExpiresAt.IsZero() {
		return errors.NewValidationError("addressProof.expiresAt", "is required")
	}
	return nil
}
