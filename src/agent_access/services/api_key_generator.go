package services

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"

	"github.com/6022-labs/agentic-agent-node/src/agent_access/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/common/access"
)

const (
	apiKeyRandomBytes = 32
	// apiKeyShownCharacters is how much of the random part the list shows to tell keys apart.
	apiKeyShownCharacters = 6
)

// ApiKeyGenerator hashes with plain SHA-256: a 256-bit random key needs no slow hash.
type ApiKeyGenerator struct{}

func NewApiKeyGenerator() *ApiKeyGenerator {
	return &ApiKeyGenerator{}
}

func (g *ApiKeyGenerator) Generate() (*interfaces.GeneratedApiKey, error) {
	random := make([]byte, apiKeyRandomBytes)
	if _, err := rand.Read(random); err != nil {
		return nil, err
	}
	key := access.ApiKeyPrefix + base64.RawURLEncoding.EncodeToString(random)
	return &interfaces.GeneratedApiKey{
		Key:    key,
		Hash:   g.Hash(key),
		Prefix: key[:len(access.ApiKeyPrefix)+apiKeyShownCharacters],
	}, nil
}

func (g *ApiKeyGenerator) Hash(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}
