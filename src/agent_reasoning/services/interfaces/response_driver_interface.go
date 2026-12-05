package interfaces

import (
	"context"
	"encoding/json"

	payment_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_payment/services/interfaces"
)

// ConversationKeyMaxLength matches the conversations.id column.
const ConversationKeyMaxLength = 128

// ResponseTurn threads its inputs onto ConversationKey; an empty key starts a conversation.
type ResponseTurn struct {
	ConversationKey string
	Instructions    string
	Model           string
	Inputs          []ResponseTurnInput
	// Payment, when set, bounds the turn by its settle-by time and settles once the turn succeeds.
	Payment *payment_interfaces.PaymentReceivePayment
}

type ResponseTurnInput struct {
	Role    string
	Content string
}

// ResponseTurnResult's ConversationKey is the caller's key, or the new conversation's id.
type ResponseTurnResult struct {
	ConversationKey string
	// Completed is false when the loop ended without a final answer; Reply is then empty.
	Completed bool
	Reply     string
	// PaymentReceipt is the settled payment's opaque receipt, empty for a free turn.
	PaymentReceipt json.RawMessage
}

type ResponseDriverInterface interface {
	// Drive answers one turn in the caller's conversation from ctx and echoes the key it sent, never the storage id.
	// It persists new inputs and the final answer; a paid turn ends by its settle-by time and returns once settled.
	Drive(ctx context.Context, turn *ResponseTurn) (*ResponseTurnResult, error)
}
