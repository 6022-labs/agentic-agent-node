package requests

import (
	"time"

	"github.com/6022-labs/agentic-agent-node/src/common/access"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/models"
	"github.com/google/uuid"
)

// AccessGrantFieldsRequest is embedded by the requests that write a grant, forwarded as-is; the runtime validates it.
type AccessGrantFieldsRequest struct {
	Name        string             `json:"name"`
	Permissions access.Permissions `json:"permissions"`
}

type CreateAccessGrantRequest struct {
	AccessGrantFieldsRequest
	Kind    string `json:"kind"    enums:"wallet,api_key"`
	Address string `json:"address"`

	// ExpiresAt cannot change later; absent means the access never expires.
	ExpiresAt *time.Time `json:"expiresAt"`
}

func (r *CreateAccessGrantRequest) ToExternal() *models.ExternalSaveAccessGrantPayload {
	return &models.ExternalSaveAccessGrantPayload{
		Kind:        r.Kind,
		Address:     r.Address,
		Name:        r.Name,
		Permissions: r.Permissions,
		ExpiresAt:   r.ExpiresAt,
	}
}

// UpdateAccessGrantRequest replaces the grant's name and permissions; its expiry is fixed.
type UpdateAccessGrantRequest struct {
	AccessGrantFieldsRequest
	Id uuid.UUID `uri:"id" json:"-"`
}

func (r *UpdateAccessGrantRequest) ToExternal() *models.ExternalSaveAccessGrantPayload {
	return &models.ExternalSaveAccessGrantPayload{
		Name:        r.Name,
		Permissions: r.Permissions,
	}
}

type DeleteAccessGrantRequest struct {
	Id uuid.UUID `uri:"id" json:"-"`
}
