package settings_test

import (
	"testing"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_knowledge/settings"
	"github.com/6022-labs/agentic-agent-node/src/common/host_configurations"
	"github.com/knadh/koanf/providers/confmap"
	"github.com/knadh/koanf/v2"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestWhenLoadingConversationSettings(t *testing.T) {
	t.Run("Given configured values", func(t *testing.T) {
		t.Parallel()

		k := koanf.New(".")
		assert.NoError(t, k.Load(confmap.Provider(map[string]any{
			"conversation.lease_duration_seconds": 90,
			"conversation.title_timeout_seconds":  45,
		}, "."), nil))

		t.Run("Should load them", func(t *testing.T) {
			t.Parallel()

			result := settings.NewConversationSettings(zap.NewNop(), k)

			assert.Equal(t, 90*time.Second, result.LeaseDuration)
			assert.Equal(t, 45*time.Second, result.TitleTimeout)
		})
	})

	t.Run("Given no configuration", func(t *testing.T) {
		t.Parallel()

		k := koanf.New(".")

		t.Run("Should fall back to the defaults", func(t *testing.T) {
			t.Parallel()

			result := settings.NewConversationSettings(zap.NewNop(), k)

			assert.Equal(t, time.Minute, result.LeaseDuration)
			assert.Equal(t, 30*time.Second, result.TitleTimeout)
		})
	})

	t.Run("Given a lease duration at the minimum", func(t *testing.T) {
		t.Parallel()

		k := koanf.New(".")
		assert.NoError(
			t,
			k.Load(confmap.Provider(map[string]any{"conversation.lease_duration_seconds": 3}, "."), nil),
		)

		t.Run("Should accept it instead of falling back to the default", func(t *testing.T) {
			t.Parallel()

			result := settings.NewConversationSettings(zap.NewNop(), k)

			assert.Equal(t, 3*time.Second, result.LeaseDuration)
		})
	})

	t.Run("Given invalid values", func(t *testing.T) {
		t.Parallel()

		k := koanf.New(".")
		assert.NoError(t, k.Load(confmap.Provider(map[string]any{
			"conversation.lease_duration_seconds": 2,
			"conversation.title_timeout_seconds":  0,
		}, "."), nil))

		t.Run("Should fall back to the defaults", func(t *testing.T) {
			t.Parallel()

			result := settings.NewConversationSettings(zap.NewNop(), k)

			assert.Equal(t, time.Minute, result.LeaseDuration)
			assert.Equal(t, 30*time.Second, result.TitleTimeout)
		})
	})

	t.Run("Given an env override", func(t *testing.T) {
		t.Setenv("CONVERSATION__LEASE_DURATION_SECONDS", "120")
		t.Setenv("CONVERSATION__TITLE_TIMEOUT_SECONDS", "90")

		k, err := host_configurations.LoadKoanfConfig()
		assert.NoError(t, err)

		t.Run("Should win over the defaults", func(t *testing.T) {
			loaded := settings.NewConversationSettings(zap.NewNop(), k)

			assert.Equal(t, 2*time.Minute, loaded.LeaseDuration)
			assert.Equal(t, 90*time.Second, loaded.TitleTimeout)
		})
	})
}
