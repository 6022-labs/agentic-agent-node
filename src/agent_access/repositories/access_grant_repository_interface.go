package repositories

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/agent_access/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/runtime_common/repositories"
	"github.com/google/uuid"
)

// AccessGrantRepositoryInterface persists the grants of the node's one agent; a missing row reads as nil.
type AccessGrantRepositoryInterface interface {
	// List returns every grant, oldest first.
	List(ctx context.Context) ([]models.AccessGrant, error)
	// ListByAddress returns every grant of a lowercase address.
	ListByAddress(ctx context.Context, address string) ([]models.AccessGrant, error)
	GetById(ctx context.Context, id uuid.UUID) (*models.AccessGrant, error)
	GetByKeyHash(ctx context.Context, keyHash string) (*models.AccessGrant, error)
	// GetByRole is for system roles, which have at most one row.
	GetByRole(
		ctx context.Context,
		role enums.AccessGrantRole,
		options ...repositories.ReadOption,
	) (*models.AccessGrant, error)
	Create(ctx context.Context, grant *models.AccessGrant) (*models.AccessGrant, error)
	Update(ctx context.Context, grant *models.AccessGrant) (*models.AccessGrant, error)
	DeleteById(ctx context.Context, id uuid.UUID) error
}
