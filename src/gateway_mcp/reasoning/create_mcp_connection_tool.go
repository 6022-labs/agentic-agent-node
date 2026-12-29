package reasoning

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/samber/lo"
)

const CreateMcpConnectionToolName = "create_mcp_connection"

type CreateMcpConnectionArgs struct {
	Name                string            `json:"name"                 jsonschema:"at most 15 letters, digits and hyphens, starting with a letter; self and names starting with mcp are reserved"`
	Url                 string            `json:"url"                  jsonschema:"MCP server url"`
	AllowedToolPatterns []string          `json:"allowedToolPatterns"  jsonschema:"regexes matched against tool names ('.*' allows every tool)"`
	HeaderAuth          map[string]string `json:"headerAuth,omitempty" jsonschema:"write-only auth header values by header name"`
}

type CreateMcpConnectionTool struct {
	createMcpConnection *use_cases.CreateMcpConnection
	toolResultWriter    *services.ToolResultWriter
}

func NewCreateMcpConnectionTool(
	createMcpConnection *use_cases.CreateMcpConnection,
	toolResultWriter *services.ToolResultWriter,
) *CreateMcpConnectionTool {
	return &CreateMcpConnectionTool{
		createMcpConnection: createMcpConnection,
		toolResultWriter:    toolResultWriter,
	}
}

func (t *CreateMcpConnectionTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        CreateMcpConnectionToolName,
		Description: "Connect the agent to an MCP server; its tools are available from the agent's next turn.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: lo.ToPtr(false)},
	}, t.handle)
}

func (t *CreateMcpConnectionTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	args CreateMcpConnectionArgs,
) (*mcp.CallToolResult, any, error) {
	response, err := t.createMcpConnection.Execute(ctx, &requests.CreateMcpConnectionRequest{
		McpConnectionRequest: requests.McpConnectionRequest{
			Name:                args.Name,
			Url:                 args.Url,
			AllowedToolPatterns: args.AllowedToolPatterns,
		},
		McpHeaderAuthRequest: requests.McpHeaderAuthRequest{HeaderAuth: args.HeaderAuth},
	})
	return t.toolResultWriter.Write(CreateMcpConnectionToolName, response, err), nil, nil
}
