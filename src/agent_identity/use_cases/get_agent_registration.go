package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/agent_identity/repositories"
	identity_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_identity/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_identity/use_cases/responses"
	"github.com/6022-labs/agentic-agent-node/src/common/errors"
)

// GetAgentRegistration returns the stored draft + status, used to pre-fill the
// form on retry after a failed mint or ENS registration.
type GetAgentRegistration struct {
	agentResolver                    identity_interfaces.AgentResolverInterface
	agentAddressRepository           repositories.AgentAddressRepositoryInterface
	agentRegistrationStateRepository repositories.AgentRegistrationStateRepositoryInterface
	runtimeRecordsProvider           identity_interfaces.RuntimeRecordsProviderInterface
}

func NewGetAgentRegistration(
	agentResolver identity_interfaces.AgentResolverInterface,
	agentAddressRepository repositories.AgentAddressRepositoryInterface,
	agentRegistrationStateRepository repositories.AgentRegistrationStateRepositoryInterface,
	runtimeRecordsProvider identity_interfaces.RuntimeRecordsProviderInterface,
) *GetAgentRegistration {
	return &GetAgentRegistration{
		agentResolver:                    agentResolver,
		agentAddressRepository:           agentAddressRepository,
		agentRegistrationStateRepository: agentRegistrationStateRepository,
		runtimeRecordsProvider:           runtimeRecordsProvider,
	}
}

func (u *GetAgentRegistration) Execute(ctx context.Context) (*responses.AgentRegistrationResponse, error) {
	agent, err := u.agentResolver.Get(ctx)
	if err != nil {
		return nil, errors.NewInternalError("agent_lookup_failed", err)
	}
	if agent == nil {
		return nil, errors.NewNotFoundError("draft_not_found", "no agent registration has been saved yet")
	}

	state, err := u.agentRegistrationStateRepository.GetByAgentId(ctx, agent.Id)
	if err != nil {
		return nil, errors.NewInternalError("state_lookup_failed", err)
	}
	// No state row means only the empty bootstrap agent exists; a real draft or mint always seeds one.
	if state == nil {
		return nil, errors.NewNotFoundError("draft_not_found", "no agent registration has been saved yet")
	}

	addresses, err := u.agentAddressRepository.GetAllByAgentId(ctx, agent.Id)
	if err != nil {
		return nil, errors.NewInternalError("agent_addresses_lookup_failed", err)
	}

	resp := &responses.AgentRegistrationResponse{}
	resp.FromModel(agent, addresses, state, u.runtimeRecordsProvider.RuntimeRecords())
	return resp, nil
}
