package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/common/errors"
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

// Execute forwards the draft to the runtime, injecting the authenticated caller as owner.
func (u *SaveAgentRegistration) Execute(
	ctx context.Context,
	req *requests.SaveAgentRegistrationRequest,
) (*responses.AgentRegistrationResponse, error) {
	if err := req.ValidateAndSanitize(); err != nil {
		return nil, err
	}
	owner, ok := helpers.CallerIdFromContext(ctx)
	if !ok {
		return nil, errors.NewUnauthorizedError("missing_owner", "authenticated address is required")
	}
	if !common.IsHexAddress(owner) {
		return nil, errors.NewUnauthorizedError("invalid_owner", "authenticated caller must be a wallet address")
	}

	payload, err := u.client.Save(ctx, &models.ExternalSaveAgentRegistrationPayload{
		ChainId:           req.ChainId,
		CollectionAddress: req.CollectionAddress,
		Owner:             common.HexToAddress(owner).Hex(),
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
