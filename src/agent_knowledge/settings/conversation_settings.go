package settings

import (
	"time"

	"github.com/knadh/koanf/v2"
	"go.uber.org/zap"
)

const ConversationSettingsKey = "conversation"

const (
	defaultLeaseDurationSeconds = 60
	defaultTitleTimeoutSeconds  = 30
)

type ConversationSettings struct {
	// LeaseDuration is how long a crashed replica holds a conversation before another turn may take it.
	LeaseDuration time.Duration
	// TitleTimeout bounds the labelling call, which runs after the turn so gets its own budget.
	TitleTimeout time.Duration
}

type conversationSettingsRaw struct {
	LeaseDurationSeconds int `koanf:"lease_duration_seconds"`
	TitleTimeoutSeconds  int `koanf:"title_timeout_seconds"`
}

func NewConversationSettings(logger *zap.Logger, k *koanf.Koanf) *ConversationSettings {
	settings := conversationSettingsRaw{
		LeaseDurationSeconds: defaultLeaseDurationSeconds,
		TitleTimeoutSeconds:  defaultTitleTimeoutSeconds,
	}
	if err := k.Unmarshal(ConversationSettingsKey, &settings); err != nil {
		logger.Fatal("failed to unmarshal conversation settings", zap.Error(err))
	}

	// Renewals run every lease/3, which must stay at least a second.
	if settings.LeaseDurationSeconds < 3 {
		logger.Warn("invalid conversation.lease_duration_seconds, defaulting to 60")
		settings.LeaseDurationSeconds = defaultLeaseDurationSeconds
	}
	if settings.TitleTimeoutSeconds <= 0 {
		logger.Warn("invalid conversation.title_timeout_seconds, defaulting to 30")
		settings.TitleTimeoutSeconds = defaultTitleTimeoutSeconds
	}

	return &ConversationSettings{
		LeaseDuration: time.Duration(settings.LeaseDurationSeconds) * time.Second,
		TitleTimeout:  time.Duration(settings.TitleTimeoutSeconds) * time.Second,
	}
}
