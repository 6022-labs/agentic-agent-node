package reasoning

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/samber/lo"
)

const DiscoverMcpServerToolsToolName = "discover_mcp_server_tools"

type DiscoverMcpServerToolsArgs struct {
	ConnectionId *string           `json:"connectionId,omitempty" jsonschema:"stored connection each missing field falls back to (see list_mcp_connections)"`
	Url          *string           `json:"url,omitempty"          jsonschema:"MCP server url; required without connectionId"`
	HeaderAuth   map[string]string `json:"headerAuth,omitempty"   jsonschema:"auth header values by header name; a blank one uses the connection's stored value, only for the same server"`
}

type DiscoverMcpServerToolsTool struct {
	discoverMcpServerTools *use_cases.DiscoverMcpServerTools
	toolArgumentDecoder    *services.ToolArgumentDecoder
	toolResultWriter       *services.ToolResultWriter
}

func NewDiscoverMcpServerToolsTool(
	discoverMcpServerTools *use_cases.DiscoverMcpServerTools,
	toolArgumentDecoder *services.ToolArgumentDecoder,
	toolResultWriter *services.ToolResultWriter,
) *DiscoverMcpServerToolsTool {
	return &DiscoverMcpServerToolsTool{
		discoverMcpServerTools: discoverMcpServerTools,
		toolArgumentDecoder:    toolArgumentDecoder,
		toolResultWriter:       toolResultWriter,
	}
}

func (t *DiscoverMcpServerToolsTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name: DiscoverMcpServerToolsToolName,
		Description: "Connect to an MCP server and list its tools. With connectionId, that connection's stored " +
			"auth headers are sent to url: only pass one you trust.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: lo.ToPtr(true), OpenWorldHint: lo.ToPtr(true)},
	}, t.handle)
}

func (t *DiscoverMcpServerToolsTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	args DiscoverMcpServerToolsArgs,
) (*mcp.CallToolResult, any, error) {
	var connectionId *uuid.UUID
	if args.ConnectionId != nil {
		id, err := t.toolArgumentDecoder.Uuid("connectionId", *args.ConnectionId)
		if err != nil {
			return t.toolResultWriter.WriteError(DiscoverMcpServerToolsToolName, err), nil, nil
		}
		connectionId = &id
	}
	response, err := t.discoverMcpServerTools.Execute(ctx, &requests.DiscoverMcpServerToolsRequest{
		ConnectionId:         connectionId,
		Url:                  args.Url,
		McpHeaderAuthRequest: requests.McpHeaderAuthRequest{HeaderAuth: args.HeaderAuth},
	})
	return t.toolResultWriter.Write(DiscoverMcpServerToolsToolName, response, err), nil, nil
}
