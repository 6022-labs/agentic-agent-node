package access

import (
	"context"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/common/access"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway_mcp/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/samber/lo"
)

const CreateAccessGrantToolName = "create_access_grant"

type CreateAccessGrantArgs struct {
	Kind        string             `json:"kind"                jsonschema:"wallet or api_key"`
	Name        string             `json:"name"                jsonschema:"label shown in the list"`
	Address     string             `json:"address,omitempty"   jsonschema:"wallet address, for kind wallet"`
	Permissions access.Permissions `json:"permissions"         jsonschema:"scope to level; scopes: identity, llm, tools, memory, payments, access; levels: read, write (includes read)"`
	ExpiresAt   *time.Time         `json:"expiresAt,omitempty" jsonschema:"expiry, RFC 3339; cannot change later; omit for none"`
}

type CreateAccessGrantTool struct {
	createAccessGrant *use_cases.CreateAccessGrant
	toolResultWriter  *services.ToolResultWriter
}

func NewCreateAccessGrantTool(
	createAccessGrant *use_cases.CreateAccessGrant,
	toolResultWriter *services.ToolResultWriter,
) *CreateAccessGrantTool {
	return &CreateAccessGrantTool{
		createAccessGrant: createAccessGrant,
		toolResultWriter:  toolResultWriter,
	}
}

func (t *CreateAccessGrantTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        CreateAccessGrantToolName,
		Description: "Let a wallet or a new API key manage the agent. A new key is returned once, in this conversation.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: lo.ToPtr(true)},
	}, t.handle)
}

func (t *CreateAccessGrantTool) handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	args CreateAccessGrantArgs,
) (*mcp.CallToolResult, any, error) {
	response, err := t.createAccessGrant.Execute(ctx, &requests.CreateAccessGrantRequest{
		AccessGrantFieldsRequest: requests.AccessGrantFieldsRequest{
			Name:        args.Name,
			Permissions: args.Permissions,
		},
		Kind:      args.Kind,
		Address:   args.Address,
		ExpiresAt: args.ExpiresAt,
	})
	return t.toolResultWriter.Write(CreateAccessGrantToolName, response, err), nil, nil
}
