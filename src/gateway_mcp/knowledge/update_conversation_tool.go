package knowledge

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/knowledge/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/knowledge/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/samber/lo"
)

const UpdateConversationToolName = "update_conversation"

type UpdateConversationArgs struct {
	ConversationId string `json:"conversationId" jsonschema:"conversation id (see list_conversations)"`
	Name           string `json:"name"           jsonschema:"new title"`
}

type UpdateConversationTool struct {
	updateConversation *use_cases.UpdateConversation
	toolResultWriter   *services.ToolResultWriter
}

func NewUpdateConversationTool(
	updateConversation *use_cases.UpdateConversation,
	toolResultWriter *services.ToolResultWriter,
) *UpdateConversationTool {
	return &UpdateConversationTool{
		updateConversation: updateConversation,
		toolResultWriter:   toolResultWriter,
	}
}

func (t *UpdateConversationTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        UpdateConversationToolName,
		Description: "Rename a conversation.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: lo.ToPtr(true)},
	}, t.handle)
}

func (t *UpdateConversationTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	args UpdateConversationArgs,
) (*mcp.CallToolResult, any, error) {
	response, err := t.updateConversation.Execute(ctx, &requests.UpdateConversationRequest{
		ConversationIdRequest:   requests.ConversationIdRequest{ConversationId: args.ConversationId},
		ConversationNameRequest: requests.ConversationNameRequest{Name: args.Name},
	})
	return t.toolResultWriter.Write(UpdateConversationToolName, response, err), nil, nil
}
