package use_cases

import (
	"context"
	"github.com/6022-labs/agentic-agent-node/src/common/access"
	access_helpers "github.com/6022-labs/agentic-agent-node/src/gateway/access/helpers"

	"github.com/6022-labs/agentic-agent-node/src/gateway/knowledge/models"
	"github.com/6022-labs/agentic-agent-node/src/gateway/knowledge/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/gateway/knowledge/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway/knowledge/use_cases/responses"
)

type CreateConversation struct {
	client interfaces.ConversationClientInterface
}

func NewCreateConversation(client interfaces.ConversationClientInterface) *CreateConversation {
	return &CreateConversation{client: client}
}

func (u *CreateConversation) Execute(
	ctx context.Context,
	request *requests.CreateConversationRequest,
) (*responses.ConversationResponse, error) {
	if err := access_helpers.RequirePermission(ctx, access.ScopeMemory, access.LevelWrite); err != nil {
		return nil, err
	}
	if err := request.ValidateAndSanitize(); err != nil {
		return nil, err
	}

	payload, err := u.client.CreateConversation(ctx, &models.ExternalCreateConversationPayload{Name: request.Name})
	if err != nil {
		return nil, err
	}

	return &responses.ConversationResponse{
		ConversationId: payload.ConversationId,
		Name:           payload.Name,
		MessageCount:   payload.MessageCount,
		CreatedAt:      payload.CreatedAt,
		UpdatedAt:      payload.UpdatedAt,
	}, nil
}
