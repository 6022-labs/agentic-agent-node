package requests

import (
	"strings"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/samber/lo"
)

// HandleA2ATaskRequest is a claimed A2A task, driven as its owner in its conversation.
type HandleA2ATaskRequest struct {
	OwnerId        string
	ConversationId string
	Instructions   string
	Model          string
	Inputs         []HandleA2ATaskInputRequest
	Payment        *TurnPaymentRequest
}

func (r *HandleA2ATaskRequest) ValidateAndSanitize() error {
	r.OwnerId = strings.TrimSpace(r.OwnerId)
	if r.OwnerId == "" {
		return errors.NewValidationError("ownerId", "cannot be empty")
	}
	r.ConversationId = strings.TrimSpace(r.ConversationId)
	if r.ConversationId == "" {
		return errors.NewValidationError("conversationId", "cannot be empty")
	}
	if r.Payment != nil {
		return r.Payment.ValidateAndSanitize()
	}
	return nil
}

// ToTurn resumes the conversation the task claimed at submit.
func (r *HandleA2ATaskRequest) ToTurn() *interfaces.ResponseTurn {
	return &interfaces.ResponseTurn{
		ConversationKey: r.ConversationId,
		Instructions:    r.Instructions,
		Model:           r.Model,
		Inputs: lo.Map(r.Inputs, func(input HandleA2ATaskInputRequest, _ int) interfaces.ResponseTurnInput {
			return interfaces.ResponseTurnInput{Role: input.Role, Content: input.Content}
		}),
		Payment: r.Payment.ToPayment(),
	}
}
