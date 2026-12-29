package repositories

import (
	"context"
	"errors"

	"github.com/6022-labs/agentic-agent-node/src/agent_identity/models"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	runtime_common_repositories "github.com/6022-labs/agentic-agent-node/src/runtime_common/repositories"
	"github.com/6022-labs/agentic-agent-node/src/runtime_db"
	"gorm.io/gorm"
)

type AgentRepository struct {
	client *runtime_db.DatabaseClient
}

func NewAgentRepository(client *runtime_db.DatabaseClient) *AgentRepository {
	return &AgentRepository{client: client}
}

func (r *AgentRepository) Get(
	ctx context.Context,
	options ...runtime_common_repositories.ReadOption,
) (*models.Agent, error) {
	var agent models.Agent
	err := r.client.GetDB(ctx, options...).First(&agent).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &agent, nil
}

func (r *AgentRepository) Upsert(ctx context.Context, agent *models.Agent) (*models.Agent, error) {
	existing, err := r.Get(ctx)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		if err := r.client.GetDB(ctx).Create(agent).Error; err != nil {
			return nil, err
		}
		return agent, nil
	}

	existing.ChainId = agent.ChainId
	existing.CollectionTokenId = agent.CollectionTokenId
	existing.CollectionAddress = agent.CollectionAddress
	existing.ProposalId = agent.ProposalId
	existing.Name = agent.Name
	existing.CloneOf = agent.CloneOf
	existing.EnsDomain = agent.EnsDomain
	existing.Creator = agent.Creator
	existing.Owner = agent.Owner
	existing.Soul = agent.Soul
	existing.Images = agent.Images
	existing.Attributes = agent.Attributes
	if err := r.client.
		GetDB(ctx).
		Save(existing).
		Error; err != nil {
		return nil, err
	}
	return existing, nil
}

func (r *AgentRepository) UpdateOnChainIdentity(ctx context.Context, agent *models.Agent) error {
	result := r.client.
		GetDB(ctx).
		Model(&models.Agent{}).
		Where("id = ?", agent.Id).
		Select("name", "clone_of", "creator", "owner", "images", "attributes", "soul", "updated_at").
		Updates(agent)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperrors.ErrAgentNotInitialized
	}
	return nil
}
