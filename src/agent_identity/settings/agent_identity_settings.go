package settings

import (
	"strings"
	"time"

	"github.com/knadh/koanf/v2"
	"go.uber.org/zap"
)

const AgentIdentitySettingsKey = "agent_identity"

// DefaultEnsBaseDomain is the parent zone used when ens_base_domain is unset.
const DefaultEnsBaseDomain = "6022.eth"

const defaultIdentitySyncIntervalSeconds = 600

const defaultCollectionCacheTtlSeconds = 60

// AgentIdentitySettings holds the agent's public URL (published as the ENS `url`
// record) and the base zone its display name is built under.
type AgentIdentitySettings struct {
	RuntimeUrl           string
	EnsBaseDomain        string
	IdentitySyncInterval time.Duration
	Collections          AgentIdentityCollectionsSettings
}

// AgentIdentityCollectionsSettings mirrors agent_identity.collections.
type AgentIdentityCollectionsSettings struct {
	// CacheTtl also delays a wallet joining or leaving a collection.
	CacheTtl time.Duration
}

type agentIdentitySettingsRaw struct {
	RuntimeUrl                  string                              `koanf:"runtime_url"`
	EnsBaseDomain               string                              `koanf:"ens_base_domain"`
	IdentitySyncIntervalSeconds int                                 `koanf:"identity_sync_interval_seconds"`
	Collections                 agentIdentityCollectionsSettingsRaw `koanf:"collections"`
}

type agentIdentityCollectionsSettingsRaw struct {
	CacheTtlSeconds int `koanf:"cache_ttl_seconds"`
}

func NewAgentIdentitySettings(logger *zap.Logger, k *koanf.Koanf) *AgentIdentitySettings {
	raw := agentIdentitySettingsRaw{
		IdentitySyncIntervalSeconds: defaultIdentitySyncIntervalSeconds,
		Collections: agentIdentityCollectionsSettingsRaw{
			CacheTtlSeconds: defaultCollectionCacheTtlSeconds,
		},
	}
	if err := k.Unmarshal(AgentIdentitySettingsKey, &raw); err != nil {
		logger.Fatal("failed to unmarshal agent identity settings", zap.Error(err))
	}

	raw.RuntimeUrl = strings.TrimSpace(raw.RuntimeUrl)
	if len(raw.RuntimeUrl) == 0 {
		logger.Fatal("please set agent_identity.runtime_url (or AGENT_IDENTITY__RUNTIME_URL env)")
	}

	raw.EnsBaseDomain = strings.TrimSpace(raw.EnsBaseDomain)
	if len(raw.EnsBaseDomain) == 0 {
		raw.EnsBaseDomain = DefaultEnsBaseDomain
	}

	if raw.IdentitySyncIntervalSeconds <= 0 {
		logger.Warn("invalid agent_identity.identity_sync_interval_seconds value, defaulting to 600")
		raw.IdentitySyncIntervalSeconds = defaultIdentitySyncIntervalSeconds
	}

	if raw.Collections.CacheTtlSeconds <= 0 {
		logger.Warn("invalid agent_identity.collections.cache_ttl_seconds value, defaulting to 60")
		raw.Collections.CacheTtlSeconds = defaultCollectionCacheTtlSeconds
	}

	return &AgentIdentitySettings{
		RuntimeUrl:           raw.RuntimeUrl,
		EnsBaseDomain:        raw.EnsBaseDomain,
		IdentitySyncInterval: time.Duration(raw.IdentitySyncIntervalSeconds) * time.Second,
		Collections: AgentIdentityCollectionsSettings{
			CacheTtl: time.Duration(raw.Collections.CacheTtlSeconds) * time.Second,
		},
	}
}
