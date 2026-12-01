package services

import (
	"github.com/6022-labs/agentic-agent-node/src/gateway/core/models"
	core_interfaces "github.com/6022-labs/agentic-agent-node/src/gateway/core/services/interfaces"
)

const (
	// signInWithXNoncePrefix keeps sign-in-with-x nonces apart from the decimal nonces payment signatures claim.
	signInWithXNoncePrefix            = "siwx:"
	signInWithXCallerResolverPriority = 20
)

// SignInWithXCallerResolver proves the caller by a SIGN-IN-WITH-X proof, which works once.
type SignInWithXCallerResolver struct {
	signInWithXVerifier core_interfaces.SignInWithXVerifierInterface
}

func NewSignInWithXCallerResolver(
	signInWithXVerifier core_interfaces.SignInWithXVerifierInterface,
) *SignInWithXCallerResolver {
	return &SignInWithXCallerResolver{signInWithXVerifier: signInWithXVerifier}
}

func (r *SignInWithXCallerResolver) Priority() int {
	return signInWithXCallerResolverPriority
}

func (r *SignInWithXCallerResolver) Resolve(
	credentials *core_interfaces.CallerCredentials,
) (*core_interfaces.ResolvedCaller, error) {
	if len(credentials.SignInWithX) == 0 {
		return nil, nil
	}
	identity, err := r.signInWithXVerifier.Verify(credentials.RoutePath, credentials.SignInWithX)
	if err != nil {
		return nil, err
	}
	return &core_interfaces.ResolvedCaller{
		Address: identity.Address,
		Proof: &models.CallerAddressProof{
			Nonce:     signInWithXNoncePrefix + identity.Nonce,
			ExpiresAt: identity.ExpiresAt,
		},
	}, nil
}
