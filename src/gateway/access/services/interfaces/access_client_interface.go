package interfaces

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/gateway/access/models"
	"github.com/google/uuid"
)

// AccessClientInterface reaches the runtime, which alone decides who has access.
type AccessClientInterface interface {
	// GetCallerAccess fails Unauthorized when the wallet or API key has no access.
	GetCallerAccess(
		ctx context.Context,
		payload *models.ExternalGetCallerAccessPayload,
	) (*models.ExternalCallerAccessPayload, error)
	ListGrants(ctx context.Context) (*models.ExternalAccessGrantListPayload, error)
	CreateGrant(
		ctx context.Context,
		payload *models.ExternalSaveAccessGrantPayload,
	) (*models.ExternalCreatedAccessGrantPayload, error)
	UpdateGrant(
		ctx context.Context,
		id uuid.UUID,
		payload *models.ExternalSaveAccessGrantPayload,
	) (*models.ExternalAccessGrantPayload, error)
	DeleteGrant(ctx context.Context, id uuid.UUID) error
}
