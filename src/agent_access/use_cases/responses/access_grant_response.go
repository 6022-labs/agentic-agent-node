package responses

import (
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_access/models"
	"github.com/6022-labs/agentic-agent-node/src/common/access"
)

// AccessGrantResponse is one grant; system grants (owner, agent) show every permission.
type AccessGrantResponse struct {
	Id          string             `json:"id"`
	Kind        string             `json:"kind"                enums:"wallet,api_key"`
	Role        string             `json:"role"                enums:"owner,agent,member"`
	Name        string             `json:"name"`
	Address     *string            `json:"address,omitempty"`
	KeyPrefix   *string            `json:"keyPrefix,omitempty"`
	ExpiresAt   *time.Time         `json:"expiresAt,omitempty"`
	Permissions access.Permissions `json:"permissions"`
	CreatedBy   *string            `json:"createdBy,omitempty"`
	CreatedAt   time.Time          `json:"createdAt"`
	UpdatedAt   time.Time          `json:"updatedAt"`
}

func (r *AccessGrantResponse) FromModel(grant *models.AccessGrant) {
	r.Id = grant.Id.String()
	r.Kind = grant.Kind.String()
	r.Role = grant.Role.String()
	r.Name = grant.Name
	r.Address = grant.Address
	r.KeyPrefix = grant.KeyPrefix
	r.ExpiresAt = grant.ExpiresAt
	r.Permissions = grant.EffectivePermissions()
	r.CreatedBy = grant.CreatedBy
	r.CreatedAt = grant.CreatedAt
	r.UpdatedAt = grant.UpdatedAt
}
