package interfaces

import "github.com/6022-labs/agentic-agent-node/src/gateway/core/models"

// CallerCredentials is what a gated request's caller presented to prove who they are; every field may be empty.
type CallerCredentials struct {
	// RoutePath is the gated route as the gateway serves it ("/a2a"), which a proof may be bound to.
	RoutePath     string
	Authorization string
	SignInWithX   string
}

// ResolvedCaller is a proven caller; Proof is set when the proof is single-use, so the runtime claims it once.
type ResolvedCaller struct {
	Address string
	Proof   *models.CallerAddressProof
}

// CallerResolverInterface proves a gated request's caller from one kind of credential.
type CallerResolverInterface interface {
	// Priority orders the resolvers, lowest first; the first one to resolve a caller wins.
	Priority() int
	// Resolve returns nil when its credential is absent, or an UnauthorizedError whose code says why it was refused.
	Resolve(credentials *CallerCredentials) (*ResolvedCaller, error)
}
