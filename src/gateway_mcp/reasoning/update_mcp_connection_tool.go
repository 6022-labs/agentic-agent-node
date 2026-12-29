package reasoning

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/samber/lo"
)

const UpdateMcpConnectionToolName = "update_mcp_connection"

type UpdateMcpConnectionArgs struct {
	Id                  string            `json:"id"                   jsonschema:"connection id (see list_mcp_connections)"`
	Name                string            `json:"name"                 jsonschema:"at most 15 letters, digits and hyphens, starting with a letter; self and names starting with mcp are reserved"`
	Url                 string            `json:"url"                  jsonschema:"MCP server url"`
	AllowedToolPatterns []string          `json:"allowedToolPatterns"  jsonschema:"regexes matched against tool names ('.*' allows every tool)"`
	HeaderAuth          map[string]string `json:"headerAuth,omitempty" jsonschema:"replaces the stored headers: an omitted one is deleted, an empty value keeps the stored one, unless the url moves to another server"`
}

type UpdateMcpConnectionTool struct {
	updateMcpConnection *use_cases.UpdateMcpConnection
	toolArgumentDecoder *services.ToolArgumentDecoder
	toolResultWriter    *services.ToolResultWriter
}

func NewUpdateMcpConnectionTool(
	updateMcpConnection *use_cases.UpdateMcpConnection,
	toolArgumentDecoder *services.ToolArgumentDecoder,
	toolResultWriter *services.ToolResultWriter,
) *UpdateMcpConnectionTool {
	return &UpdateMcpConnectionTool{
		updateMcpConnection: updateMcpConnection,
		toolArgumentDecoder: toolArgumentDecoder,
		toolResultWriter:    toolResultWriter,
	}
}

func (t *UpdateMcpConnectionTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name: UpdateMcpConnectionToolName,
		Description: "Replace an MCP connection: its name, url, allowed tools and auth headers. To keep the stored " +
			"credentials, send each name of headerAuthKeys (see list_mcp_connections) in headerAuth with " +
			"an empty value: they are then sent to url.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: lo.ToPtr(true)},
	}, t.handle)
}

func (t *UpdateMcpConnectionTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	args UpdateMcpConnectionArgs,
) (*mcp.CallToolResult, any, error) {
	id, err := t.toolArgumentDecoder.Uuid("id", args.Id)
	if err != nil {
		return t.toolResultWriter.WriteError(UpdateMcpConnectionToolName, err), nil, nil
	}
	response, err := t.updateMcpConnection.Execute(ctx, &requests.UpdateMcpConnectionRequest{
		Id: id,
		McpConnectionRequest: requests.McpConnectionRequest{
			Name:                args.Name,
			Url:                 args.Url,
			AllowedToolPatterns: args.AllowedToolPatterns,
		},
		McpHeaderAuthRequest: requests.McpHeaderAuthRequest{HeaderAuth: args.HeaderAuth},
	})
	return t.toolResultWriter.Write(UpdateMcpConnectionToolName, response, err), nil, nil
}
