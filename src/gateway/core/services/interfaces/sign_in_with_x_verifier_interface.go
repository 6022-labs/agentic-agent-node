package interfaces

import "time"

// SignInWithXIdentity is a wallet a sign-in-with-x proof proved, and the nonce that proof may spend once.
type SignInWithXIdentity struct {
	Address   string
	Nonce     string
	ExpiresAt time.Time
}

// SignInWithXVerifierInterface checks a SIGN-IN-WITH-X header against the challenges this gateway issues.
type SignInWithXVerifierInterface interface {
	// Verify returns the proven wallet, or an UnauthorizedError whose code is the spec's invalid_siwx_* reason.
	Verify(routePath string, header string) (*SignInWithXIdentity, error)
}
