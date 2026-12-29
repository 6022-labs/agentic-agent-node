package repositories

import (
	"context"
	"errors"

	"github.com/6022-labs/agentic-agent-node/src/agent_access/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/models/enums"
	runtime_common_repositories "github.com/6022-labs/agentic-agent-node/src/runtime_common/repositories"
	"github.com/6022-labs/agentic-agent-node/src/runtime_db"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AccessGrantRepository struct {
	client *runtime_db.DatabaseClient
}

func NewAccessGrantRepository(client *runtime_db.DatabaseClient) *AccessGrantRepository {
	return &AccessGrantRepository{client: client}
}

func (r *AccessGrantRepository) List(ctx context.Context) ([]models.AccessGrant, error) {
	var entities []models.AccessGrant
	if err := r.client.GetDB(ctx).Order("created_at ASC, id ASC").Find(&entities).Error; err != nil {
		return nil, err
	}
	return entities, nil
}

func (r *AccessGrantRepository) ListByAddress(ctx context.Context, address string) ([]models.AccessGrant, error) {
	var entities []models.AccessGrant
	if err := r.client.GetDB(ctx).
		Where("address = ?", address).
		Order("created_at ASC, id ASC").
		Find(&entities).
		Error; err != nil {
		return nil, err
	}
	return entities, nil
}

func (r *AccessGrantRepository) GetById(ctx context.Context, id uuid.UUID) (*models.AccessGrant, error) {
	return r.first(r.client.GetDB(ctx).Where("id = ?", id))
}

func (r *AccessGrantRepository) GetByKeyHash(ctx context.Context, keyHash string) (*models.AccessGrant, error) {
	return r.first(r.client.GetDB(ctx).Where("key_hash = ?", keyHash))
}

func (r *AccessGrantRepository) GetByRole(
	ctx context.Context,
	role enums.AccessGrantRole,
	options ...runtime_common_repositories.ReadOption,
) (*models.AccessGrant, error) {
	return r.first(r.client.GetDB(ctx, options...).Where("role = ?", role))
}

func (r *AccessGrantRepository) Create(ctx context.Context, grant *models.AccessGrant) (*models.AccessGrant, error) {
	if err := r.client.GetDB(ctx).Create(grant).Error; err != nil {
		return nil, err
	}
	return grant, nil
}

func (r *AccessGrantRepository) Update(ctx context.Context, grant *models.AccessGrant) (*models.AccessGrant, error) {
	if err := r.client.GetDB(ctx).Save(grant).Error; err != nil {
		return nil, err
	}
	return grant, nil
}

func (r *AccessGrantRepository) DeleteById(ctx context.Context, id uuid.UUID) error {
	return r.client.GetDB(ctx).Delete(&models.AccessGrant{}, "id = ?", id).Error
}

func (r *AccessGrantRepository) first(query *gorm.DB) (*models.AccessGrant, error) {
	var entity models.AccessGrant
	err := query.First(&entity).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &entity, nil
}
