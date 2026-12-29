package models

import (
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_access/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/common/access"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ApiKeyCallerIdPrefix namespaces an API key's caller id apart from wallet addresses.
const ApiKeyCallerIdPrefix = "api-key:"

// AccessGrant lets one wallet or API key manage the agent.
type AccessGrant struct {
	Id      uuid.UUID             `gorm:"primaryKey;size:36"`
	AgentId uuid.UUID             `gorm:"not null;size:36;uniqueIndex:uq_access_grants_agent_role_address,priority:1"`
	Kind    enums.AccessGrantKind `gorm:"not null;size:16"`
	Role    enums.AccessGrantRole `gorm:"not null;size:16;uniqueIndex:uq_access_grants_agent_role_address,priority:2"`
	Name    string                `gorm:"not null;size:64"`

	// Address is lowercase; null for an API key.
	Address *string `gorm:"size:42;uniqueIndex:uq_access_grants_agent_role_address,priority:3"`

	// KeyHash is the key's SHA-256; the key itself is never stored.
	KeyHash   *string `gorm:"size:64;uniqueIndex:uq_access_grants_key_hash"`
	KeyPrefix *string `gorm:"size:16"`
	ExpiresAt *time.Time

	// Permissions is empty for system grants, whose role opens everything.
	Permissions access.Permissions `gorm:"not null;type:text;serializer:json"`

	CreatedBy *string   `gorm:"size:128"`
	CreatedAt time.Time `gorm:"not null"`
	UpdatedAt time.Time `gorm:"not null"`
}

func (AccessGrant) TableName() string {
	return "access_grants"
}

func (g *AccessGrant) BeforeCreate(_ *gorm.DB) error {
	if g.Id == uuid.Nil {
		g.Id = uuid.New()
	}
	if g.CreatedAt.IsZero() {
		g.CreatedAt = time.Now()
	}
	return nil
}

func (g *AccessGrant) BeforeSave(_ *gorm.DB) error {
	g.UpdatedAt = time.Now()
	return nil
}

func (g *AccessGrant) EffectivePermissions() access.Permissions {
	if g.Role.IsSystem() {
		return access.NewFullPermissions()
	}
	return g.Permissions
}

func (g *AccessGrant) IsExpired(now time.Time) bool {
	return g.ExpiresAt != nil && !now.Before(*g.ExpiresAt)
}

// CallerId is the id the grant's holder acts under: its address, or its namespaced grant id for an API key.
func (g *AccessGrant) CallerId() string {
	if g.Address != nil {
		return *g.Address
	}
	return ApiKeyCallerIdPrefix + g.Id.String()
}
