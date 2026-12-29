package model_builders

import (
	"strings"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_access/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/common/access"
	"github.com/ethereum/go-ethereum/common"
	"github.com/go-faker/faker/v4"
	"github.com/google/uuid"
	"github.com/samber/lo"
)

type AccessGrantBuilder struct {
	grant models.AccessGrant
}

// NewAccessGrantBuilder starts from a wallet that may read the identity.
func NewAccessGrantBuilder() *AccessGrantBuilder {
	address := common.BytesToAddress(append(uuidBytes(), uuidBytes()...)).Hex()
	return &AccessGrantBuilder{grant: models.AccessGrant{
		Id:          uuid.New(),
		AgentId:     uuid.New(),
		Kind:        enums.AccessGrantKindWallet,
		Role:        enums.AccessGrantRoleMember,
		Name:        faker.Word(),
		Address:     lo.ToPtr(strings.ToLower(address)),
		Permissions: access.Permissions{access.ScopeIdentity: access.LevelRead},
	}}
}

func uuidBytes() []byte {
	id := uuid.New()
	return id[:]
}

func (b *AccessGrantBuilder) WithAgentId(agentId uuid.UUID) *AccessGrantBuilder {
	b.grant.AgentId = agentId
	return b
}

func (b *AccessGrantBuilder) WithRole(role enums.AccessGrantRole) *AccessGrantBuilder {
	b.grant.Role = role
	return b
}

func (b *AccessGrantBuilder) WithName(name string) *AccessGrantBuilder {
	b.grant.Name = name
	return b
}

func (b *AccessGrantBuilder) WithAddress(address string) *AccessGrantBuilder {
	b.grant.Address = &address
	return b
}

// WithApiKey turns the grant into an API key's, which has no address.
func (b *AccessGrantBuilder) WithApiKey(keyHash string) *AccessGrantBuilder {
	b.grant.Kind = enums.AccessGrantKindApiKey
	b.grant.Address = nil
	b.grant.KeyHash = &keyHash
	b.grant.KeyPrefix = lo.ToPtr("ank_abcdef")
	return b
}

func (b *AccessGrantBuilder) WithPermissions(permissions access.Permissions) *AccessGrantBuilder {
	b.grant.Permissions = permissions
	return b
}

func (b *AccessGrantBuilder) WithExpiresAt(expiresAt time.Time) *AccessGrantBuilder {
	b.grant.ExpiresAt = &expiresAt
	return b
}

func (b *AccessGrantBuilder) WithCreatedAt(createdAt time.Time) *AccessGrantBuilder {
	b.grant.CreatedAt = createdAt
	return b
}

func (b *AccessGrantBuilder) Build() *models.AccessGrant {
	grant := b.grant
	return &grant
}
