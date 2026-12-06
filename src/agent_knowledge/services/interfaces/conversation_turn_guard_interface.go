package interfaces

import "context"

// ConversationTurnGuardInterface runs one turn at a time per conversation, across replicas.
type ConversationTurnGuardInterface interface {
	// Acquire leases the conversation and renews it until release; ErrConversationBusy when another turn holds it.
	// A lease lost to failed renewals is only logged.
	Acquire(ctx context.Context, conversationId string) (release func(), err error)
}
