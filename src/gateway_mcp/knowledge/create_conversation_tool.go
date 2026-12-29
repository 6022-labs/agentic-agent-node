package knowledge

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/knowledge/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/knowledge/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/samber/lo"
)

const CreateConversationToolName = "create_conversation"

type CreateConversationArgs struct {
	Name string `json:"name" jsonschema:"short title"`
}

type CreateConversationTool struct {
	createConversation *use_cases.CreateConversation
	toolResultWriter   *services.ToolResultWriter
}

func NewCreateConversationTool(
	createConversation *use_cases.CreateConversation,
	toolResultWriter *services.ToolResultWriter,
) *CreateConversationTool {
	return &CreateConversationTool{
		createConversation: createConversation,
		toolResultWriter:   toolResultWriter,
	}
}

func (t *CreateConversationTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        CreateConversationToolName,
		Description: "Open a new named conversation and return its id.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: lo.ToPtr(false)},
	}, t.handle)
}

func (t *CreateConversationTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	args CreateConversationArgs,
) (*mcp.CallToolResult, any, error) {
	response, err := t.createConversation.Execute(ctx, &requests.CreateConversationRequest{
		ConversationNameRequest: requests.ConversationNameRequest{Name: args.Name},
	})
	return t.toolResultWriter.Write(CreateConversationToolName, response, err), nil, nil
}
