package interfaces

import (
	"context"

	identity_models "github.com/6022-labs/agentic-agent-node/src/agent_identity/models"
	identity_enums "github.com/6022-labs/agentic-agent-node/src/agent_identity/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/models"
)

// AgentContext is what the agent brings to every response: identity, model, guidance and enabled tools.
type AgentContext struct {
	Agent         *identity_models.Agent
	Addresses     map[identity_enums.AddressType]string
	LLMConnection *models.LLMConnection
	Guidance      string
	SelfTools     []*models.Tool
	MCPTools      map[*models.MCPConnection][]*models.Tool
}

type AgentContextLoaderInterface interface {
	// Load reads the minted agent, its LLM connection and guidance, its enabled self tools and the
	// allowed tools of each MCP connection; it fails when the agent or its LLM connection is missing.
	Load(ctx context.Context) (*AgentContext, error)
}
