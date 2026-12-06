package repositories

import (
	"context"
	"errors"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_knowledge/models"
	"github.com/6022-labs/agentic-agent-node/src/runtime_db"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ConversationRepository struct {
	client *runtime_db.DatabaseClient
}

func NewConversationRepository(client *runtime_db.DatabaseClient) *ConversationRepository {
	return &ConversationRepository{client: client}
}

func (r *ConversationRepository) Ensure(ctx context.Context, conversation *models.Conversation) (bool, error) {
	result := r.client.GetDB(ctx).
		Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "id"}}, DoNothing: true}).
		Create(conversation)
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected > 0, nil
}

func (r *ConversationRepository) Create(
	ctx context.Context,
	conversation *models.Conversation,
) (*models.Conversation, error) {
	if err := r.client.GetDB(ctx).Create(conversation).Error; err != nil {
		return nil, err
	}
	return conversation, nil
}

func (r *ConversationRepository) GetById(ctx context.Context, id string) (*models.Conversation, error) {
	var entity models.Conversation
	err := r.client.GetDB(ctx).First(&entity, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &entity, nil
}

func (r *ConversationRepository) GetByIdAndAgentIdAndCallerId(
	ctx context.Context,
	id string,
	agentId uuid.UUID,
	callerId *string,
) (*models.Conversation, error) {
	var entity models.Conversation
	query := r.client.GetDB(ctx).Where("id = ? AND agent_id = ?", id, agentId)
	err := r.scopeToCallerId(query, callerId).First(&entity).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &entity, nil
}

func (r *ConversationRepository) ExistsByAgentIdAndCallerIdAndName(
	ctx context.Context,
	agentId uuid.UUID,
	callerId *string,
	name string,
	excludedId *string,
) (bool, error) {
	query := r.client.GetDB(ctx).
		Model(&models.Conversation{}).
		Where("agent_id = ? AND name = ?", agentId, name)

	if callerId != nil {
		query = query.Where("caller_id = ?", *callerId)
	} else {
		query = query.Where("caller_id IS NULL")
	}

	if excludedId != nil {
		query = query.Where("id <> ?", *excludedId)
	}

	var total int64
	if err := query.Limit(1).Count(&total).Error; err != nil {
		return false, err
	}
	return total > 0, nil
}

func (r *ConversationRepository) Update(
	ctx context.Context,
	conversation *models.Conversation,
) (*models.Conversation, error) {
	// A rename mid-turn must not overwrite the lease.
	if err := r.client.GetDB(ctx).Omit("lease_id", "lease_until").Save(conversation).Error; err != nil {
		return nil, err
	}
	return conversation, nil
}

func (r *ConversationRepository) ClaimLease(
	ctx context.Context,
	id string,
	leaseId string,
	leaseDuration time.Duration,
) (bool, error) {
	now := r.now()
	// UpdateColumns: a lease must not touch updated_at.
	err := r.client.GetDB(ctx).
		Model(&models.Conversation{}).
		Where("id = ? AND (lease_id IS NULL OR lease_until IS NULL OR lease_until < ?)", id, now).
		UpdateColumns(map[string]any{"lease_id": leaseId, "lease_until": now.Add(leaseDuration)}).
		Error
	if err != nil {
		return false, err
	}
	return r.heldBy(ctx, id, leaseId)
}

func (r *ConversationRepository) RenewLease(
	ctx context.Context,
	id string,
	leaseId string,
	leaseDuration time.Duration,
) (bool, error) {
	err := r.client.GetDB(ctx).
		Model(&models.Conversation{}).
		Where("id = ? AND lease_id = ?", id, leaseId).
		UpdateColumns(map[string]any{"lease_until": r.now().Add(leaseDuration)}).
		Error
	if err != nil {
		return false, err
	}
	return r.heldBy(ctx, id, leaseId)
}

// heldBy reads the lease back: mysql reports an unchanged row as unaffected.
func (r *ConversationRepository) heldBy(ctx context.Context, id string, leaseId string) (bool, error) {
	conversation, err := r.GetById(ctx, id)
	if err != nil || conversation == nil {
		return false, err
	}
	return conversation.LeaseId != nil && *conversation.LeaseId == leaseId, nil
}

func (r *ConversationRepository) ReleaseLease(ctx context.Context, id string, leaseId string) error {
	return r.client.GetDB(ctx).
		Model(&models.Conversation{}).
		Where("id = ? AND lease_id = ?", id, leaseId).
		UpdateColumns(map[string]any{"lease_id": nil, "lease_until": nil}).
		Error
}

func (r *ConversationRepository) now() time.Time {
	return r.normalize(time.Now())
}

// normalize keeps one zone and whole seconds: sqlite compares datetimes as text.
func (r *ConversationRepository) normalize(t time.Time) time.Time {
	return t.UTC().Truncate(time.Second)
}

func (r *ConversationRepository) ListByAgentId(
	ctx context.Context,
	agentId uuid.UUID,
	callerId *string,
	offset *int,
	limit *int,
) ([]models.Conversation, error) {
	query := r.scopeToCallerId(r.client.GetDB(ctx).Where("agent_id = ?", agentId), callerId).
		Order("created_at DESC")

	if limit != nil {
		query = query.Limit(*limit)
	}
	if offset != nil {
		query = query.Offset(*offset)
	}

	var entities []models.Conversation
	if err := query.Find(&entities).Error; err != nil {
		return nil, err
	}
	return entities, nil
}

func (r *ConversationRepository) CountByAgentId(
	ctx context.Context,
	agentId uuid.UUID,
	callerId *string,
) (uint, error) {
	var total int64
	query := r.client.GetDB(ctx).Model(&models.Conversation{}).Where("agent_id = ?", agentId)
	if err := r.scopeToCallerId(query, callerId).Count(&total).Error; err != nil {
		return 0, err
	}
	return uint(total), nil
}

// scopeToCallerId: nil leaves the query unscoped.
func (r *ConversationRepository) scopeToCallerId(query *gorm.DB, callerId *string) *gorm.DB {
	if callerId == nil {
		return query
	}
	return query.Where("caller_id = ?", *callerId)
}
