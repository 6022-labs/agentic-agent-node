package knowledge

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/knowledge/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/knowledge/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const ListConversationMessagesToolName = "list_conversation_messages"

type ListConversationMessagesArgs struct {
	ConversationId string `json:"conversationId" jsonschema:"conversation id (see list_conversations)"`
}

type ListConversationMessagesTool struct {
	listConversationMessages *use_cases.ListConversationMessages
	toolResultWriter         *services.ToolResultWriter
}

func NewListConversationMessagesTool(
	listConversationMessages *use_cases.ListConversationMessages,
	toolResultWriter *services.ToolResultWriter,
) *ListConversationMessagesTool {
	return &ListConversationMessagesTool{
		listConversationMessages: listConversationMessages,
		toolResultWriter:         toolResultWriter,
	}
}

func (t *ListConversationMessagesTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        ListConversationMessagesToolName,
		Description: "Read the messages of a conversation.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, t.handle)
}

func (t *ListConversationMessagesTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	args ListConversationMessagesArgs,
) (*mcp.CallToolResult, any, error) {
	response, err := t.listConversationMessages.Execute(ctx, &requests.ListConversationMessagesRequest{
		ConversationIdRequest: requests.ConversationIdRequest{ConversationId: args.ConversationId},
	})
	return t.toolResultWriter.Write(ListConversationMessagesToolName, response, err), nil, nil
}
