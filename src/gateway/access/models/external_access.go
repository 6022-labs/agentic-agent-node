package models

import (
	"time"

	"github.com/6022-labs/agentic-agent-node/src/common/access"
)

// ExternalGetCallerAccessPayload is the body /internal/access/caller accepts.
type ExternalGetCallerAccessPayload struct {
	Address string `json:"address,omitempty"`
	ApiKey  string `json:"apiKey,omitempty"`
}

type ExternalCallerAccessPayload struct {
	CallerId    string             `json:"callerId"`
	Kind        string             `json:"kind"`
	Role        string             `json:"role"`
	Permissions access.Permissions `json:"permissions"`
	Minted      bool               `json:"minted"`
}

type ExternalAccessGrantPayload struct {
	Id          string             `json:"id"`
	Kind        string             `json:"kind"`
	Role        string             `json:"role"`
	Name        string             `json:"name"`
	Address     *string            `json:"address"`
	KeyPrefix   *string            `json:"keyPrefix"`
	ExpiresAt   *time.Time         `json:"expiresAt"`
	Permissions access.Permissions `json:"permissions"`
	CreatedBy   *string            `json:"createdBy"`
	CreatedAt   time.Time          `json:"createdAt"`
	UpdatedAt   time.Time          `json:"updatedAt"`
}

type ExternalAccessGrantListPayload struct {
	Grants []ExternalAccessGrantPayload `json:"grants"`
}

// ExternalCreatedAccessGrantPayload carries the API key itself, this once only.
type ExternalCreatedAccessGrantPayload struct {
	ExternalAccessGrantPayload
	ApiKey *string `json:"apiKey"`
}

// ExternalSaveAccessGrantPayload creates or updates a grant; an update ignores Kind, Address and ExpiresAt.
type ExternalSaveAccessGrantPayload struct {
	Kind        string             `json:"kind,omitempty"`
	Address     string             `json:"address,omitempty"`
	Name        string             `json:"name"`
	Permissions access.Permissions `json:"permissions"`
	ExpiresAt   *time.Time         `json:"expiresAt,omitempty"`
}
