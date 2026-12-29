package use_cases

import (
	"context"
	"github.com/6022-labs/agentic-agent-node/src/common/access"
	access_helpers "github.com/6022-labs/agentic-agent-node/src/gateway/access/helpers"

	"github.com/6022-labs/agentic-agent-node/src/common/helpers"
	"github.com/6022-labs/agentic-agent-node/src/gateway/identity/models"
	gateway_interfaces "github.com/6022-labs/agentic-agent-node/src/gateway/identity/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/gateway/identity/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway/identity/use_cases/responses"
	"github.com/ethereum/go-ethereum/common"
	"github.com/samber/lo"
)

type SaveAgentRegistration struct {
	client gateway_interfaces.AgentRegistrationClientInterface
}

func NewSaveAgentRegistration(client gateway_interfaces.AgentRegistrationClientInterface) *SaveAgentRegistration {
	return &SaveAgentRegistration{client: client}
}

// Execute forwards the draft to the runtime, naming the caller's wallet as owner, which counts only before mint.
func (u *SaveAgentRegistration) Execute(
	ctx context.Context,
	req *requests.SaveAgentRegistrationRequest,
) (*responses.AgentRegistrationResponse, error) {
	if err := access_helpers.RequirePermission(ctx, access.ScopeIdentity, access.LevelWrite); err != nil {
		return nil, err
	}
	if err := req.ValidateAndSanitize(); err != nil {
		return nil, err
	}
	// An API key names no owner.
	owner := ""
	if callerId, _ := helpers.CallerIdFromContext(ctx); common.IsHexAddress(callerId) {
		owner = common.HexToAddress(callerId).Hex()
	}

	payload, err := u.client.Save(ctx, &models.ExternalSaveAgentRegistrationPayload{
		ChainId:           req.ChainId,
		CollectionAddress: req.CollectionAddress,
		Owner:             owner,
		Name:              req.Name,
		CloneOf:           req.CloneOf,
		Image:             req.Image,
		Attributes:        req.Attributes,
	})
	if err != nil {
		return nil, err
	}
	return u.toResponse(payload), nil
}

func (u *SaveAgentRegistration) toResponse(
	p *models.ExternalAgentRegistrationPayload,
) *responses.AgentRegistrationResponse {
	return &responses.AgentRegistrationResponse{
		ChainId:           p.ChainId,
		CollectionAddress: p.CollectionAddress,
		TokenId:           p.TokenId,
		ProposalId:        p.ProposalId,
		Name:              p.Name,
		CloneOf:           p.CloneOf,
		Owner:             p.Owner,
		Addresses:         p.Addresses,
		EnsDomain:         p.EnsDomain,
		Images:            p.Images,
		Attributes:        p.Attributes,
		MintStatus:        p.MintStatus,
		EnsStatus:         p.EnsStatus,
		EnsRecords: lo.Map(p.EnsRecords, func(record models.ExternalKeyValue, _ int) responses.KeyValue {
			return responses.KeyValue{Key: record.Key, Value: record.Value}
		}),
	}
}
