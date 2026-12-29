package services_test

import (
	"strings"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_access/services"
	"github.com/stretchr/testify/assert"
)

type WhenGeneratingApiKeyTestingSuite struct {
	sut *services.ApiKeyGenerator
}

func WhenGeneratingApiKeyBeforeEach(t *testing.T) *WhenGeneratingApiKeyTestingSuite {

	return &WhenGeneratingApiKeyTestingSuite{
		sut: services.NewApiKeyGenerator(),
	}
}

func TestWhenGeneratingApiKey(t *testing.T) {
	t.Parallel()

	t.Run("Given a new key", func(t *testing.T) {
		t.Parallel()

		t.Run("Should prefix it with ank_", func(t *testing.T) {
			t.Parallel()

			suite := WhenGeneratingApiKeyBeforeEach(t)

			key, err := suite.sut.Generate()

			assert.NoError(t, err)
			assert.Len(t, key.Key, 47)
			assert.True(t, strings.HasPrefix(key.Key, "ank_"))
		})

		t.Run("Should return the hash its holder will be looked up by", func(t *testing.T) {
			t.Parallel()

			suite := WhenGeneratingApiKeyBeforeEach(t)

			key, err := suite.sut.Generate()

			assert.NoError(t, err)
			assert.Len(t, key.Hash, 64)
			assert.Equal(t, suite.sut.Hash(key.Key), key.Hash)
		})

		t.Run("Should show only its first characters", func(t *testing.T) {
			t.Parallel()

			suite := WhenGeneratingApiKeyBeforeEach(t)

			key, err := suite.sut.Generate()

			assert.NoError(t, err)
			assert.Equal(t, key.Key[:10], key.Prefix)
		})
	})

	t.Run("Given two new keys", func(t *testing.T) {
		t.Parallel()

		t.Run("Should make them different", func(t *testing.T) {
			t.Parallel()

			suite := WhenGeneratingApiKeyBeforeEach(t)

			first, err := suite.sut.Generate()
			assert.NoError(t, err)
			second, err := suite.sut.Generate()
			assert.NoError(t, err)

			assert.NotEqual(t, first.Key, second.Key)
			assert.NotEqual(t, first.Hash, second.Hash)
		})
	})
}
