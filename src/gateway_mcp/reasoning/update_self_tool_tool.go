package reasoning

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/samber/lo"
)

const UpdateSelfToolToolName = "update_self_tool"

type UpdateSelfToolArgs struct {
	Id      string `json:"id"      jsonschema:"self tool id (see list_self_tools)"`
	Enabled *bool  `json:"enabled" jsonschema:"whether the agent may use it"`
}

type UpdateSelfToolTool struct {
	updateSelfTool      *use_cases.UpdateSelfTool
	toolArgumentDecoder *services.ToolArgumentDecoder
	toolResultWriter    *services.ToolResultWriter
}

func NewUpdateSelfToolTool(
	updateSelfTool *use_cases.UpdateSelfTool,
	toolArgumentDecoder *services.ToolArgumentDecoder,
	toolResultWriter *services.ToolResultWriter,
) *UpdateSelfToolTool {
	return &UpdateSelfToolTool{
		updateSelfTool:      updateSelfTool,
		toolArgumentDecoder: toolArgumentDecoder,
		toolResultWriter:    toolResultWriter,
	}
}

func (t *UpdateSelfToolTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        UpdateSelfToolToolName,
		Description: "Enable or disable one of the agent's built-in tools.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: lo.ToPtr(true)},
	}, t.handle)
}

func (t *UpdateSelfToolTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	args UpdateSelfToolArgs,
) (*mcp.CallToolResult, any, error) {
	id, err := t.toolArgumentDecoder.Uuid("id", args.Id)
	if err != nil {
		return t.toolResultWriter.WriteError(UpdateSelfToolToolName, err), nil, nil
	}
	response, err := t.updateSelfTool.Execute(ctx, &requests.UpdateSelfToolRequest{
		Id:      id,
		Enabled: args.Enabled,
	})
	return t.toolResultWriter.Write(UpdateSelfToolToolName, response, err), nil, nil
}
