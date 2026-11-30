package settings

import (
	"time"

	"github.com/knadh/koanf/v2"
	"go.uber.org/zap"
)

const JobProcessingSettingsKey = "job_processing"

const (
	defaultTickIntervalSeconds  = 1
	defaultLeaseDurationSeconds = 60
	defaultMaxConcurrentJobs    = 8
	defaultMaxAttempts          = 3
	defaultRetentionHours       = 168
	defaultPurgeIntervalSeconds = 3600
)

type JobProcessingSettings struct {
	TickInterval time.Duration
	// LeaseDuration is how long a crashed replica holds a job before another may take it.
	LeaseDuration     time.Duration
	MaxConcurrentJobs int
	// MaxAttempts caps claims, so a job crashing its replica stops.
	MaxAttempts   int
	Retention     time.Duration
	PurgeInterval time.Duration
}

type jobProcessingSettingsRaw struct {
	TickIntervalSeconds  int `koanf:"tick_interval_seconds"`
	LeaseDurationSeconds int `koanf:"lease_duration_seconds"`
	MaxConcurrentJobs    int `koanf:"max_concurrent_jobs"`
	MaxAttempts          int `koanf:"max_attempts"`
	RetentionHours       int `koanf:"retention_hours"`
	PurgeIntervalSeconds int `koanf:"purge_interval_seconds"`
}

func NewJobProcessingSettings(logger *zap.Logger, k *koanf.Koanf) *JobProcessingSettings {
	settings := jobProcessingSettingsRaw{
		TickIntervalSeconds:  defaultTickIntervalSeconds,
		LeaseDurationSeconds: defaultLeaseDurationSeconds,
		MaxConcurrentJobs:    defaultMaxConcurrentJobs,
		MaxAttempts:          defaultMaxAttempts,
		RetentionHours:       defaultRetentionHours,
		PurgeIntervalSeconds: defaultPurgeIntervalSeconds,
	}
	if err := k.Unmarshal(JobProcessingSettingsKey, &settings); err != nil {
		logger.Fatal("failed to unmarshal job processing settings", zap.Error(err))
	}

	if settings.TickIntervalSeconds <= 0 {
		logger.Warn("invalid job_processing.tick_interval_seconds, defaulting to 1")
		settings.TickIntervalSeconds = defaultTickIntervalSeconds
	}
	// Renewals run every lease/3, which must stay at least a second.
	if settings.LeaseDurationSeconds < 3 {
		logger.Warn("invalid job_processing.lease_duration_seconds, defaulting to 60")
		settings.LeaseDurationSeconds = defaultLeaseDurationSeconds
	}
	if settings.MaxConcurrentJobs <= 0 {
		logger.Warn("invalid job_processing.max_concurrent_jobs, defaulting to 8")
		settings.MaxConcurrentJobs = defaultMaxConcurrentJobs
	}
	if settings.MaxAttempts <= 0 {
		logger.Warn("invalid job_processing.max_attempts, defaulting to 3")
		settings.MaxAttempts = defaultMaxAttempts
	}
	if settings.RetentionHours <= 0 {
		logger.Warn("invalid job_processing.retention_hours, defaulting to 168")
		settings.RetentionHours = defaultRetentionHours
	}

	if settings.PurgeIntervalSeconds <= 0 {
		logger.Warn("invalid job_processing.purge_interval_seconds, defaulting to 3600")
		settings.PurgeIntervalSeconds = defaultPurgeIntervalSeconds
	}

	return &JobProcessingSettings{
		TickInterval:      time.Duration(settings.TickIntervalSeconds) * time.Second,
		LeaseDuration:     time.Duration(settings.LeaseDurationSeconds) * time.Second,
		MaxConcurrentJobs: settings.MaxConcurrentJobs,
		MaxAttempts:       settings.MaxAttempts,
		Retention:         time.Duration(settings.RetentionHours) * time.Hour,
		PurgeInterval:     time.Duration(settings.PurgeIntervalSeconds) * time.Second,
	}
}
