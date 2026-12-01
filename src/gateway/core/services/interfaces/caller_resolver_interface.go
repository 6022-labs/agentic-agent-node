package interfaces

import "github.com/6022-labs/agentic-agent-node/src/gateway/core/models"

// CallerCredentials is what a gated request's caller presented to prove who they are; every field may be empty.
type CallerCredentials struct {
	Authorization string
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
	// Resolve returns nil when its credential is absent or unusable; an error is an unexpected failure.
	Resolve(credentials *CallerCredentials) (*ResolvedCaller, error)
}
