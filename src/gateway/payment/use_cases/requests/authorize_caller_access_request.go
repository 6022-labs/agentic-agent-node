package requests

import (
	"strings"

	"github.com/6022-labs/agentic-agent-node/src/common/errors"
)

// AuthorizeCallerAccessRequest is every credential a gated route's caller may present, read raw from its headers.
type AuthorizeCallerAccessRequest struct {
	// RoutePath is the gated route as the gateway serves it ("/a2a"), behind the public prefix.
	RoutePath        string
	Authorization    string
	PaymentSignature string
	SignInWithX      string
}

func (r *AuthorizeCallerAccessRequest) ValidateAndSanitize() error {
	r.RoutePath = strings.TrimSpace(r.RoutePath)
	r.Authorization = strings.TrimSpace(r.Authorization)
	r.PaymentSignature = strings.TrimSpace(r.PaymentSignature)
	r.SignInWithX = strings.TrimSpace(r.SignInWithX)

	if !strings.HasPrefix(r.RoutePath, "/") {
		return errors.NewValidationError("routePath", "must start with /")
	}
	return nil
}
