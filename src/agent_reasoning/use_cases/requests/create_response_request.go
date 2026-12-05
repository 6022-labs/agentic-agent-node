package requests

import (
	"slices"
	"strconv"
	"strings"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/common/errors"
)

// CreateResponseRequest is the /internal/responses body. The gateway normalizes
// the OpenAI Responses request before forwarding, so input arrives as a plain
// array of message items and conversation as a plain {id} — no union legs here.
type CreateResponseRequest struct {
	Model              string            `json:"model,omitempty"`
	Instructions       string            `json:"instructions,omitempty"`
	Input              []InputMessage    `json:"input"`
	Conversation       *ConversationRef  `json:"conversation,omitempty"`
	PreviousResponseId string            `json:"previous_response_id,omitempty"`
	Temperature        *float64          `json:"temperature,omitempty"`
	TopP               *float64          `json:"top_p,omitempty"`
	MaxOutputTokens    *int              `json:"max_output_tokens,omitempty"`
	Store              *bool             `json:"store,omitempty"`
	Stream             bool              `json:"stream,omitempty"`
	Metadata           map[string]string `json:"metadata,omitempty"`
	// Payment is settled only after a successful turn.
	Payment *TurnPaymentRequest `json:"payment,omitempty"`
}

type InputMessage struct {
	Type    string `json:"type,omitempty"`
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ConversationRef struct {
	Id string `json:"id"`
}

// ConversationKey is the history key — previous_response_id wins, then
// conversation. Empty means a fresh conversation.
func (r *CreateResponseRequest) ConversationKey() string {
	if key := strings.TrimSpace(r.PreviousResponseId); key != "" {
		return key
	}
	if r.Conversation != nil {
		return strings.TrimSpace(r.Conversation.Id)
	}
	return ""
}

func (r *CreateResponseRequest) ToTurn() *interfaces.ResponseTurn {
	inputs := make([]interfaces.ResponseTurnInput, 0, len(r.Input))
	for _, message := range r.Input {
		inputs = append(inputs, interfaces.ResponseTurnInput{Role: message.Role, Content: message.Content})
	}
	return &interfaces.ResponseTurn{
		ConversationKey: r.ConversationKey(),
		Instructions:    r.Instructions,
		Model:           r.Model,
		Inputs:          inputs,
		Payment:         r.Payment.ToPayment(),
	}
}

// inputRoles excludes system (session context only enters via instructions) and tool (orphan rows break pairing).
var inputRoles = []string{
	"user",
	"assistant",
}

func (r *CreateResponseRequest) ValidateAndSanitize() error {
	if len(r.Input) == 0 {
		return errors.NewValidationError("input", "cannot be empty")
	}
	for index := range r.Input {
		if len(strings.TrimSpace(r.Input[index].Content)) == 0 {
			return errors.NewValidationError(
				"input",
				"message content cannot be empty, check input at index "+strconv.Itoa(index),
			)
		}
		if !slices.Contains(inputRoles, r.Input[index].Role) {
			return errors.NewValidationError(
				"input",
				"invalid role, must be one of: "+strings.Join(
					inputRoles,
					", ",
				)+", check input at index "+strconv.Itoa(
					index,
				),
			)
		}
	}
	if r.Payment != nil {
		return r.Payment.ValidateAndSanitize()
	}
	return nil
}
