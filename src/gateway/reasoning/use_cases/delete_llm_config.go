package use_cases

import (
	"context"
	"github.com/6022-labs/agentic-agent-node/src/common/access"
	access_helpers "github.com/6022-labs/agentic-agent-node/src/gateway/access/helpers"

	gateway_interfaces "github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/services/interfaces"
)

type DeleteLlmConfig struct {
	client gateway_interfaces.LLMConfigClientInterface
}

func NewDeleteLlmConfig(client gateway_interfaces.LLMConfigClientInterface) *DeleteLlmConfig {
	return &DeleteLlmConfig{client: client}
}

func (u *DeleteLlmConfig) Execute(ctx context.Context) error {
	if err := access_helpers.RequirePermission(ctx, access.ScopeLlm, access.LevelWrite); err != nil {
		return err
	}
	return u.client.Delete(ctx)
}
