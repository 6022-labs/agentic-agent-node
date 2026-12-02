package settings_test

import (
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/runtime_common/settings"
	"github.com/knadh/koanf/providers/confmap"
	"github.com/knadh/koanf/v2"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

func TestWhenLoadingPaymentReceiveSettings(t *testing.T) {
	t.Parallel()

	t.Run("Given configured facilitators", func(t *testing.T) {
		t.Parallel()

		k := koanf.New(".")
		inferenceLoopSettings := &settings.InferenceLoopSettings{MaxDurationSeconds: 300}
		_ = k.Load(confmap.Provider(map[string]any{
			"payment.receive.facilitators": map[string]any{
				"80002": map[string]any{"base_url": "https://x402-amoy.polygon.technology/"},
				"84532": map[string]any{"base_url": "https://x402.org/facilitator"},
			},
		}, "."), nil)

		t.Run("Should resolve the base urls", func(t *testing.T) {
			t.Parallel()

			result := settings.NewPaymentReceiveSettings(zap.NewNop(), k, reachableChains(), inferenceLoopSettings)

			amoy, ok := result.Facilitators.BaseUrlFor("eip155:80002")
			assert.True(t, ok)
			assert.Equal(t, "https://x402-amoy.polygon.technology", amoy)

			base, ok := result.Facilitators.BaseUrlFor("eip155:84532")
			assert.True(t, ok)
			assert.Equal(t, "https://x402.org/facilitator", base)
		})

		t.Run("Should list the networks in order", func(t *testing.T) {
			t.Parallel()

			result := settings.NewPaymentReceiveSettings(zap.NewNop(), k, reachableChains(), inferenceLoopSettings)

			assert.Equal(t, []string{"eip155:80002", "eip155:84532"}, result.Facilitators.Networks())
		})
	})

	t.Run("Given a facilitator with and without an explicit timeout", func(t *testing.T) {
		t.Parallel()

		k := koanf.New(".")
		inferenceLoopSettings := &settings.InferenceLoopSettings{MaxDurationSeconds: 300}
		_ = k.Load(confmap.Provider(map[string]any{
			"payment.receive.facilitators": map[string]any{
				"80002": map[string]any{"base_url": "https://x402-amoy.polygon.technology", "max_timeout_seconds": 120},
				"84532": map[string]any{"base_url": "https://x402.org/facilitator"},
			},
		}, "."), nil)

		t.Run("Should keep the explicit timeout", func(t *testing.T) {
			t.Parallel()

			entries := settings.NewPaymentReceiveSettings(
				zap.NewNop(),
				k,
				reachableChains(),
				inferenceLoopSettings,
			).Facilitators.Entries()

			if assert.Len(t, entries, 2) {
				assert.Equal(t, "eip155:80002", entries[0].Network)
				assert.Equal(t, 120, entries[0].MaxTimeoutSeconds)
			}
		})

		t.Run("Should default the missing timeout to the turn budget plus the settlement margin", func(t *testing.T) {
			t.Parallel()

			entries := settings.NewPaymentReceiveSettings(
				zap.NewNop(),
				k,
				reachableChains(),
				inferenceLoopSettings,
			).Facilitators.Entries()

			if assert.Len(t, entries, 2) {
				assert.Equal(t, "eip155:84532", entries[1].Network)
				assert.Equal(t, 390, entries[1].MaxTimeoutSeconds)
			}
		})

		t.Run("Should log a warning with the chain id", func(t *testing.T) {
			t.Parallel()

			core, logs := observer.New(zap.WarnLevel)

			settings.NewPaymentReceiveSettings(zap.New(core), k, reachableChains(), inferenceLoopSettings)

			warnings := logs.All()
			if assert.Len(t, warnings, 1) {
				assert.Contains(t, warnings[0].Message, "fails to settle")
				assert.Equal(t, "80002", warnings[0].ContextMap()["chainId"])
			}
		})

		t.Run("Should report each network's timeout", func(t *testing.T) {
			t.Parallel()

			result := settings.NewPaymentReceiveSettings(zap.NewNop(), k, reachableChains(), inferenceLoopSettings)

			assert.Equal(t, 120, result.Facilitators.MaxTimeoutSecondsFor("eip155:80002"))
			assert.Equal(t, 390, result.Facilitators.MaxTimeoutSecondsFor("eip155:84532"))
		})
	})

	t.Run("Given a raised turn budget", func(t *testing.T) {
		t.Parallel()

		k := koanf.New(".")
		inferenceLoopSettings := &settings.InferenceLoopSettings{MaxDurationSeconds: 900}
		_ = k.Load(confmap.Provider(map[string]any{
			"payment.receive.facilitators": map[string]any{
				"84532": map[string]any{"base_url": "https://x402.org/facilitator"},
			},
		}, "."), nil)

		t.Run("Should default the timeout to follow it", func(t *testing.T) {
			t.Parallel()

			result := settings.NewPaymentReceiveSettings(zap.NewNop(), k, reachableChains(), inferenceLoopSettings)

			assert.Equal(t, 990, result.Facilitators.MaxTimeoutSecondsFor("eip155:84532"))
		})
	})

	t.Run("Given a network with no configured facilitator", func(t *testing.T) {
		t.Parallel()

		k := koanf.New(".")
		inferenceLoopSettings := &settings.InferenceLoopSettings{MaxDurationSeconds: 300}

		t.Run("Should report it as not configured", func(t *testing.T) {
			t.Parallel()

			result := settings.NewPaymentReceiveSettings(zap.NewNop(), k, reachableChains(), inferenceLoopSettings)

			baseUrl, ok := result.Facilitators.BaseUrlFor("eip155:8453")
			assert.False(t, ok)
			assert.Empty(t, baseUrl)
			assert.Empty(t, result.Facilitators.Networks())
		})

		// Free prices on that network still bound how long their signatures live.
		t.Run("Should report the default timeout for it", func(t *testing.T) {
			t.Parallel()

			result := settings.NewPaymentReceiveSettings(zap.NewNop(), k, reachableChains(), inferenceLoopSettings)

			assert.Equal(t, 60, result.Facilitators.MaxTimeoutSecondsFor("eip155:8453"))
		})
	})

	t.Run("Given a facilitator whose chain has no RPC", func(t *testing.T) {
		t.Parallel()

		k := koanf.New(".")
		inferenceLoopSettings := &settings.InferenceLoopSettings{MaxDurationSeconds: 300}
		_ = k.Load(confmap.Provider(map[string]any{
			"payment.receive.facilitators": map[string]any{
				// 8453 has a facilitator but no entry in reachableChains().
				"8453": map[string]any{"base_url": "https://x402.org/facilitator"},
			},
		}, "."), nil)

		t.Run("Should fail fast — the node could never validate its assets", func(t *testing.T) {
			t.Parallel()

			// WriteThenPanic turns logger.Fatal into a panic so the guard is assertable.
			logger := zap.NewNop().WithOptions(
				zap.WithFatalHook(zapcore.WriteThenPanic),
			)

			assert.Panics(t, func() {
				settings.NewPaymentReceiveSettings(logger, k, reachableChains(), inferenceLoopSettings)
			})
		})
	})

	t.Run("Given the legacy payment.facilitators key", func(t *testing.T) {
		t.Parallel()

		k := koanf.New(".")
		inferenceLoopSettings := &settings.InferenceLoopSettings{MaxDurationSeconds: 300}
		_ = k.Load(confmap.Provider(map[string]any{
			"payment.facilitators": map[string]any{
				"80002": map[string]any{"base_url": "https://x402-amoy.polygon.technology"},
			},
		}, "."), nil)

		t.Run("Should refuse to boot rather than settle nothing", func(t *testing.T) {
			t.Parallel()

			fatalLogger := zap.NewNop().WithOptions(zap.WithFatalHook(zapcore.WriteThenPanic))

			assert.Panics(t, func() {
				settings.NewPaymentReceiveSettings(fatalLogger, k, reachableChains(), inferenceLoopSettings)
			})
		})
	})
}
