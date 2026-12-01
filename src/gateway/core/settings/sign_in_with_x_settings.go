package settings

import (
	"strings"
	"time"

	"github.com/knadh/koanf/v2"
	"go.uber.org/zap"
)

const SignInWithXSettingsKey = "sign_in_with_x"

const (
	defaultSignInWithXChallengeTtlSeconds = 300
	defaultSignInWithXStatement           = "Sign in to call this agent"
)

// SignInWithXSettings shapes the sign-in-with-x challenge a 402 offers.
type SignInWithXSettings struct {
	ChallengeTtlSeconds int    `koanf:"challenge_ttl_seconds"`
	Statement           string `koanf:"statement"`
}

func NewSignInWithXSettings(logger *zap.Logger, k *koanf.Koanf) *SignInWithXSettings {
	settings := SignInWithXSettings{
		ChallengeTtlSeconds: defaultSignInWithXChallengeTtlSeconds,
		Statement:           defaultSignInWithXStatement,
	}
	if err := k.Unmarshal(SignInWithXSettingsKey, &settings); err != nil {
		logger.Fatal("failed to unmarshal sign-in-with-x settings", zap.Error(err))
	}

	if settings.ChallengeTtlSeconds <= 0 {
		logger.Warn("invalid sign_in_with_x.challenge_ttl_seconds, defaulting to 300")
		settings.ChallengeTtlSeconds = defaultSignInWithXChallengeTtlSeconds
	}
	settings.Statement = strings.TrimSpace(settings.Statement)
	// An empty env template value means "unset", as for siwe.statement.
	if len(settings.Statement) == 0 {
		settings.Statement = defaultSignInWithXStatement
	}
	// EIP-4361 gives the statement one line; a newline would forge the fields after it.
	if strings.ContainsAny(settings.Statement, "\r\n") {
		logger.Warn("sign_in_with_x.statement spans several lines, using the default")
		settings.Statement = defaultSignInWithXStatement
	}

	return &settings
}

func (s *SignInWithXSettings) ChallengeTtl() time.Duration {
	return time.Duration(s.ChallengeTtlSeconds) * time.Second
}
