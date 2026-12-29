package identity

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/identity/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/identity/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/samber/lo"
)

const SaveAgentRegistrationToolName = "save_agent_registration"

type SaveAgentRegistrationArgs struct {
	ChainId           string            `json:"chainId"           jsonschema:"EVM chain id, e.g. 80002"`
	CollectionAddress string            `json:"collectionAddress" jsonschema:"collection to mint into (see list_agent_collections)"`
	Name              string            `json:"name"              jsonschema:"ENS label: lowercase letters, digits and hyphens, at most 63"`
	CloneOf           *uint64           `json:"cloneOf,omitempty" jsonschema:"token id this agent clones"`
	Attributes        map[string]string `json:"attributes"        jsonschema:"NFT attributes; must include a non-empty role"`
	Image             string            `json:"image"             jsonschema:"PNG, JPEG, GIF or WebP image in standard base64, about 3 MB at most"`
}

type SaveAgentRegistrationTool struct {
	saveAgentRegistration *use_cases.SaveAgentRegistration
	toolArgumentDecoder   *services.ToolArgumentDecoder
	toolResultWriter      *services.ToolResultWriter
}

func NewSaveAgentRegistrationTool(
	saveAgentRegistration *use_cases.SaveAgentRegistration,
	toolArgumentDecoder *services.ToolArgumentDecoder,
	toolResultWriter *services.ToolResultWriter,
) *SaveAgentRegistrationTool {
	return &SaveAgentRegistrationTool{
		saveAgentRegistration: saveAgentRegistration,
		toolArgumentDecoder:   toolArgumentDecoder,
		toolResultWriter:      toolResultWriter,
	}
}

func (t *SaveAgentRegistrationTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name: SaveAgentRegistrationToolName,
		Description: "Save the agent's registration draft, replacing the current one; the signed-in wallet becomes " +
			"its owner. Only call it before the mint: later it would no longer match the NFT. The images " +
			"are pinned to IPFS, which is public.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: lo.ToPtr(true)},
	}, t.handle)
}

func (t *SaveAgentRegistrationTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	args SaveAgentRegistrationArgs,
) (*mcp.CallToolResult, any, error) {
	image, err := t.toolArgumentDecoder.File("image", args.Image)
	if err != nil {
		return t.toolResultWriter.WriteError(SaveAgentRegistrationToolName, err), nil, nil
	}
	response, err := t.saveAgentRegistration.Execute(ctx, &requests.SaveAgentRegistrationRequest{
		ChainIdRequest:    requests.ChainIdRequest{ChainId: args.ChainId},
		CollectionAddress: args.CollectionAddress,
		Name:              args.Name,
		CloneOf:           args.CloneOf,
		Attributes:        args.Attributes,
		Image:             image,
	})
	return t.toolResultWriter.Write(SaveAgentRegistrationToolName, response, err), nil, nil
}
