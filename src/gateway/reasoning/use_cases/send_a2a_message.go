package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/models"
	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases/responses"
)

type SendA2AMessageInterface interface {
	// Execute relays one A2A call to the runtime; errors are a non-JSON body, a payment refusal or a transport failure.
	Execute(ctx context.Context, request *requests.SendA2AMessageRequest) (*responses.SendA2AMessageResponse, error)
}

type SendA2AMessage struct {
	a2aMessageClient interfaces.A2AMessageClientInterface
}

func NewSendA2AMessage(a2aMessageClient interfaces.A2AMessageClientInterface) *SendA2AMessage {
	return &SendA2AMessage{a2aMessageClient: a2aMessageClient}
}

func (u *SendA2AMessage) Execute(
	ctx context.Context,
	request *requests.SendA2AMessageRequest,
) (*responses.SendA2AMessageResponse, error) {
	if err := request.ValidateAndSanitize(); err != nil {
		return nil, err
	}
	result, err := u.a2aMessageClient.Send(ctx, &models.ExternalA2AMessagePayload{
		Request: request.Body,
		Payment: request.Payment,
		Version: request.Version,
	})
	if err != nil {
		return nil, err
	}
	return &responses.SendA2AMessageResponse{
		Body:           result.Response,
		TurnServed:     result.TurnServed,
		PaymentReceipt: result.PaymentReceipt,
	}, nil
}
