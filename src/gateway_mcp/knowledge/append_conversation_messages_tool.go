package knowledge

import (
	"context"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/gateway/core/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/gateway/knowledge/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/knowledge/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/samber/lo"
)

const AppendConversationMessagesToolName = "append_conversation_messages"

type AppendConversationMessagesArgs struct {
	ConversationId string                          `json:"conversationId" jsonschema:"conversation id (see list_conversations)"`
	Messages       []AppendConversationMessageArgs `json:"messages"       jsonschema:"messages to add"`
}

type AppendConversationMessageArgs struct {
	Role      string    `json:"role"      jsonschema:"user or assistant"`
	Content   string    `json:"content"   jsonschema:"message text"`
	Timestamp time.Time `json:"timestamp" jsonschema:"when it was sent, RFC 3339"`
}

type AppendConversationMessagesTool struct {
	appendConversationMessages *use_cases.AppendConversationMessages
	toolResultWriter           *services.ToolResultWriter
}

func NewAppendConversationMessagesTool(
	appendConversationMessages *use_cases.AppendConversationMessages,
	toolResultWriter *services.ToolResultWriter,
) *AppendConversationMessagesTool {
	return &AppendConversationMessagesTool{
		appendConversationMessages: appendConversationMessages,
		toolResultWriter:           toolResultWriter,
	}
}

func (t *AppendConversationMessagesTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name: AppendConversationMessagesToolName,
		Description: "Add messages to a conversation's memory without running a turn. An unknown conversationId " +
			"opens a new conversation.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: lo.ToPtr(false)},
	}, t.handle)
}

func (t *AppendConversationMessagesTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	args AppendConversationMessagesArgs,
) (*mcp.CallToolResult, any, error) {
	messages := make([]requests.AppendConversationMessageInput, 0, len(args.Messages))
	for _, message := range args.Messages {
		messages = append(messages, requests.AppendConversationMessageInput{
			Role:      enums.MessageRole(message.Role),
			Content:   message.Content,
			Timestamp: message.Timestamp,
		})
	}
	response, err := t.appendConversationMessages.Execute(ctx, &requests.AppendConversationMessagesRequest{
		ConversationIdRequest: requests.ConversationIdRequest{ConversationId: args.ConversationId},
		Messages:              messages,
	})
	return t.toolResultWriter.Write(AppendConversationMessagesToolName, response, err), nil, nil
}
