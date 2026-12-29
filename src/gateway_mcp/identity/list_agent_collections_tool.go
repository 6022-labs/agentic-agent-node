package identity

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/identity/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/identity/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const ListAgentCollectionsToolName = "list_agent_collections"

type ListAgentCollectionsArgs struct {
	ChainId string `json:"chainId" jsonschema:"EVM chain id, e.g. 80002"`
}

type ListAgentCollectionsTool struct {
	listAgentCollections *use_cases.ListAgentCollections
	toolResultWriter     *services.ToolResultWriter
}

func NewListAgentCollectionsTool(
	listAgentCollections *use_cases.ListAgentCollections,
	toolResultWriter *services.ToolResultWriter,
) *ListAgentCollectionsTool {
	return &ListAgentCollectionsTool{
		listAgentCollections: listAgentCollections,
		toolResultWriter:     toolResultWriter,
	}
}

func (t *ListAgentCollectionsTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        ListAgentCollectionsToolName,
		Description: "List the 6022 agent collections governed on a chain.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, t.handle)
}

func (t *ListAgentCollectionsTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	args ListAgentCollectionsArgs,
) (*mcp.CallToolResult, any, error) {
	response, err := t.listAgentCollections.Execute(ctx, &requests.ListAgentCollectionsRequest{
		ChainIdRequest: requests.ChainIdRequest{ChainId: args.ChainId},
	})
	return t.toolResultWriter.Write(ListAgentCollectionsToolName, response, err), nil, nil
}
