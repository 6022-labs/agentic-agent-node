package settings_test

import (
	"testing"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/settings"
	"github.com/6022-labs/agentic-agent-node/src/common/host_configurations"
	"github.com/knadh/koanf/providers/confmap"
	"github.com/knadh/koanf/v2"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestWhenLoadingJobProcessingSettings(t *testing.T) {
	t.Run("Given configured values", func(t *testing.T) {
		t.Parallel()

		k := koanf.New(".")
		assert.NoError(t, k.Load(confmap.Provider(map[string]any{
			"job_processing.max_tick_interval_seconds": 1200,
			"job_processing.lease_duration_seconds":    90,
			"job_processing.max_concurrent_jobs":       3,
			"job_processing.max_attempts":              5,
			"job_processing.retention_hours":           24,
			"job_processing.purge_interval_seconds":    600,
		}, "."), nil))

		t.Run("Should load them", func(t *testing.T) {
			t.Parallel()

			result := settings.NewJobProcessingSettings(zap.NewNop(), k)

			assert.Equal(t, 20*time.Minute, result.MaxTickInterval)
			assert.Equal(t, 90*time.Second, result.LeaseDuration)
			assert.Equal(t, 3, result.MaxConcurrentJobs)
			assert.Equal(t, 5, result.MaxAttempts)
			assert.Equal(t, 24*time.Hour, result.Retention)
			assert.Equal(t, 10*time.Minute, result.PurgeInterval)
		})
	})

	t.Run("Given no configuration", func(t *testing.T) {
		t.Parallel()

		k := koanf.New(".")

		t.Run("Should fall back to the defaults", func(t *testing.T) {
			t.Parallel()

			result := settings.NewJobProcessingSettings(zap.NewNop(), k)

			assert.Equal(t, 15*time.Minute, result.MaxTickInterval)
			assert.Equal(t, time.Minute, result.LeaseDuration)
			assert.Equal(t, 8, result.MaxConcurrentJobs)
			assert.Equal(t, 3, result.MaxAttempts)
			assert.Equal(t, 168*time.Hour, result.Retention)
			assert.Equal(t, time.Hour, result.PurgeInterval)
		})
	})

	t.Run("Given a lease duration at the minimum", func(t *testing.T) {
		t.Parallel()

		k := koanf.New(".")
		assert.NoError(
			t,
			k.Load(confmap.Provider(map[string]any{"job_processing.lease_duration_seconds": 3}, "."), nil),
		)

		t.Run("Should accept it instead of falling back to the default", func(t *testing.T) {
			t.Parallel()

			result := settings.NewJobProcessingSettings(zap.NewNop(), k)

			assert.Equal(t, 3*time.Second, result.LeaseDuration)
		})
	})

	t.Run("Given invalid values", func(t *testing.T) {
		t.Parallel()

		k := koanf.New(".")
		assert.NoError(t, k.Load(confmap.Provider(map[string]any{
			"job_processing.max_tick_interval_seconds": 0,
			"job_processing.lease_duration_seconds":    2,
			"job_processing.max_concurrent_jobs":       -1,
			"job_processing.max_attempts":              0,
			"job_processing.retention_hours":           -3,
			"job_processing.purge_interval_seconds":    0,
		}, "."), nil))

		t.Run("Should fall back to the defaults", func(t *testing.T) {
			t.Parallel()

			result := settings.NewJobProcessingSettings(zap.NewNop(), k)

			assert.Equal(t, 15*time.Minute, result.MaxTickInterval)
			assert.Equal(t, time.Minute, result.LeaseDuration)
			assert.Equal(t, 8, result.MaxConcurrentJobs)
			assert.Equal(t, 3, result.MaxAttempts)
			assert.Equal(t, 168*time.Hour, result.Retention)
			assert.Equal(t, time.Hour, result.PurgeInterval)
		})
	})

	t.Run("Given an env override", func(t *testing.T) {
		t.Setenv("JOB_PROCESSING__MAX_ATTEMPTS", "7")
		t.Setenv("JOB_PROCESSING__LEASE_DURATION_SECONDS", "120")
		t.Setenv("JOB_PROCESSING__MAX_TICK_INTERVAL_SECONDS", "1800")

		k, err := host_configurations.LoadKoanfConfig()
		assert.NoError(t, err)

		t.Run("Should win over the defaults", func(t *testing.T) {
			loaded := settings.NewJobProcessingSettings(zap.NewNop(), k)

			assert.Equal(t, 7, loaded.MaxAttempts)
			assert.Equal(t, 2*time.Minute, loaded.LeaseDuration)
			assert.Equal(t, 30*time.Minute, loaded.MaxTickInterval)
		})
	})
}
