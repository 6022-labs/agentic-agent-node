package interfaces

import "github.com/6022-labs/agentic-agent-node/src/agent_identity/models"

// AgentCollectionVerifierInterface checks that addresses are 6022 agent collections the node can read.
type AgentCollectionVerifierInterface interface {
	// VerifyAll reads each distinct collection once and returns the index of the first failing one (-1 if none),
	// with ErrCollectionChainUnreachable or ErrUnknownCollection from common/errors, or an UnavailableError.
	VerifyAll(collections []models.AgentCollectionRef) (int, error)
}
