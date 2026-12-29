package responses

import (
	"time"

	"github.com/6022-labs/agentic-agent-node/src/common/access"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/models"
)

// AccessGrantResponse is one grant; the owner and agent wallets show every permission and cannot be changed.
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

type ListAccessGrantsResponse struct {
	Grants []AccessGrantResponse `json:"grants"`
}

// CreateAccessGrantResponse carries the API key itself, this once only.
type CreateAccessGrantResponse struct {
	AccessGrantResponse
	ApiKey *string `json:"apiKey,omitempty"`
}

func ToAccessGrantResponse(p *models.ExternalAccessGrantPayload) *AccessGrantResponse {
	return &AccessGrantResponse{
		Id:          p.Id,
		Kind:        p.Kind,
		Role:        p.Role,
		Name:        p.Name,
		Address:     p.Address,
		KeyPrefix:   p.KeyPrefix,
		ExpiresAt:   p.ExpiresAt,
		Permissions: p.Permissions,
		CreatedBy:   p.CreatedBy,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
}
