package use_cases

import (
	"context"
	stderrors "errors"

	identity_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_identity/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/repositories"
	reasoning_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/helpers"
)

// credentialsRejectedMessage reaches the console verbatim, so it names what the user can fix.
const credentialsRejectedMessage = "the server rejected these credentials — check the API key"

// AbstractMCPConnectionUseCase carries the persistence, secret storage and
// requester every MCP connection use case needs, plus the shared server probe.
type AbstractMCPConnectionUseCase struct {
	*AbstractReasoningUseCase
	mcpConnectionRepository    repositories.MCPConnectionRepositoryInterface
	mcpHeaderAuthSecretStorage reasoning_interfaces.MCPHeaderAuthSecretStorageInterface
	mcpRequester               reasoning_interfaces.McpRequesterInterface
}

func NewAbstractMCPConnectionUseCase(
	mcpConnectionRepository repositories.MCPConnectionRepositoryInterface,
	mcpHeaderAuthSecretStorage reasoning_interfaces.MCPHeaderAuthSecretStorageInterface,
	mcpRequester reasoning_interfaces.McpRequesterInterface,
	agentResolver identity_interfaces.AgentResolverInterface,
) *AbstractMCPConnectionUseCase {
	return &AbstractMCPConnectionUseCase{
		AbstractReasoningUseCase:   NewAbstractReasoningUseCase(agentResolver),
		mcpConnectionRepository:    mcpConnectionRepository,
		mcpHeaderAuthSecretStorage: mcpHeaderAuthSecretStorage,
		mcpRequester:               mcpRequester,
	}
}

// requireSameServer refuses to send a stored header value to another server than the one it was saved for.
func (u *AbstractMCPConnectionUseCase) requireSameServer(
	stored *models.MCPConnection,
	targetUrl string,
	headerName string,
) error {
	if helpers.IsSameOrigin(stored.Url, targetUrl) {
		return nil
	}
	return errors.NewValidationError("headerAuth", "enter the value for "+headerName+" again: the server has changed")
}

// listTools probes the server, blaming the headers when it refused them and the url otherwise.
func (u *AbstractMCPConnectionUseCase) listTools(
	ctx context.Context,
	mcpConnection *models.MCPConnection,
) ([]*models.Tool, error) {
	tools, err := u.mcpRequester.ListTools(ctx, mcpConnection)
	if err != nil {
		if stderrors.Is(err, reasoning_interfaces.ErrMCPUnauthorized) {
			return nil, errors.NewValidationError("headerAuth", credentialsRejectedMessage)
		}
		return nil, errors.NewValidationError("url", "failed to list tools: "+err.Error())
	}
	return tools, nil
}
