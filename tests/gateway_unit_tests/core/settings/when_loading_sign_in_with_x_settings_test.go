package settings_test

import (
	"testing"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/common/host_configurations"
	"github.com/6022-labs/agentic-agent-node/src/gateway/core/settings"
	"github.com/knadh/koanf/providers/confmap"
	"github.com/knadh/koanf/v2"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestWhenLoadingSignInWithXSettings(t *testing.T) {
	t.Run("Given no configuration", func(t *testing.T) {
		t.Run("Should default the sign-in-with-x challenge", func(t *testing.T) {
			loaded := settings.NewSignInWithXSettings(zap.NewNop(), koanf.New("."))

			assert.Equal(t, 300, loaded.ChallengeTtlSeconds)
			assert.Equal(t, 5*time.Minute, loaded.ChallengeTtl())
			assert.Equal(t, "Sign in to call this agent", loaded.Statement)
		})
	})

	t.Run("Given configured values", func(t *testing.T) {
		k := koanf.New(".")
		_ = k.Load(confmap.Provider(map[string]any{
			"sign_in_with_x": map[string]any{
				"challenge_ttl_seconds": 120,
				"statement":             "  Prove who you are  ",
			},
		}, "."), nil)

		t.Run("Should take them, trimmed", func(t *testing.T) {
			loaded := settings.NewSignInWithXSettings(zap.NewNop(), k)

			assert.Equal(t, 120, loaded.ChallengeTtlSeconds)
			assert.Equal(t, "Prove who you are", loaded.Statement)
		})
	})

	t.Run("Given a non-positive ttl", func(t *testing.T) {
		k := koanf.New(".")
		_ = k.Load(confmap.Provider(map[string]any{
			"sign_in_with_x.challenge_ttl_seconds": 0,
		}, "."), nil)

		t.Run("Should correct it rather than refuse to boot", func(t *testing.T) {
			loaded := settings.NewSignInWithXSettings(zap.NewNop(), k)

			assert.Equal(t, 300, loaded.ChallengeTtlSeconds)
		})
	})

	t.Run("Given an empty statement", func(t *testing.T) {
		k := koanf.New(".")
		_ = k.Load(confmap.Provider(map[string]any{
			"sign_in_with_x.statement": "  ",
		}, "."), nil)

		t.Run("Should fall back to the default statement", func(t *testing.T) {
			loaded := settings.NewSignInWithXSettings(zap.NewNop(), k)

			assert.Equal(t, "Sign in to call this agent", loaded.Statement)
		})
	})

	t.Run("Given a statement spanning several lines", func(t *testing.T) {
		k := koanf.New(".")
		_ = k.Load(confmap.Provider(map[string]any{
			"sign_in_with_x.statement": "Sign in\nURI: https://evil.example",
		}, "."), nil)

		t.Run("Should fall back to the default statement", func(t *testing.T) {
			loaded := settings.NewSignInWithXSettings(zap.NewNop(), k)

			assert.Equal(t, "Sign in to call this agent", loaded.Statement)
		})
	})

	t.Run("Given an env override", func(t *testing.T) {
		t.Setenv("SIGN_IN_WITH_X__CHALLENGE_TTL_SECONDS", "90")
		t.Setenv("SIGN_IN_WITH_X__STATEMENT", "From the env")

		k, err := host_configurations.LoadKoanfConfig()
		assert.NoError(t, err)

		t.Run("Should win over the defaults", func(t *testing.T) {
			loaded := settings.NewSignInWithXSettings(zap.NewNop(), k)

			assert.Equal(t, 90, loaded.ChallengeTtlSeconds)
			assert.Equal(t, "From the env", loaded.Statement)
		})
	})
}
