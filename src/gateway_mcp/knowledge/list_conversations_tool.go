package knowledge

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/knowledge/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/knowledge/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const ListConversationsToolName = "list_conversations"

type ListConversationsArgs struct {
	Page            *uint `json:"page,omitempty"            jsonschema:"page number, 1-based; defaults to 1"`
	ElementsPerPage *uint `json:"elementsPerPage,omitempty" jsonschema:"conversations per page, at most 100; defaults to 10"`
}

type ListConversationsTool struct {
	listConversations *use_cases.ListConversations
	toolResultWriter  *services.ToolResultWriter
}

func NewListConversationsTool(
	listConversations *use_cases.ListConversations,
	toolResultWriter *services.ToolResultWriter,
) *ListConversationsTool {
	return &ListConversationsTool{
		listConversations: listConversations,
		toolResultWriter:  toolResultWriter,
	}
}

func (t *ListConversationsTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name: ListConversationsToolName,
		Description: "List the signed-in wallet's conversations, most recent first (all of them for the agent " +
			"owner).",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, t.handle)
}

func (t *ListConversationsTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	args ListConversationsArgs,
) (*mcp.CallToolResult, any, error) {
	response, err := t.listConversations.Execute(ctx, &requests.ListConversationsRequest{
		Page:            args.Page,
		ElementsPerPage: args.ElementsPerPage,
	})
	return t.toolResultWriter.Write(ListConversationsToolName, response, err), nil, nil
}
