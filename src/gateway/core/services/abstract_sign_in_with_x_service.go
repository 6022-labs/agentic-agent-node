package services

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/common/x402"
	core_settings "github.com/6022-labs/agentic-agent-node/src/gateway/core/settings"
	identity_settings "github.com/6022-labs/agentic-agent-node/src/gateway/identity/settings"
)

const (
	// The nonce is 8 random bytes then 8 MAC bytes, hex: the spec's 32 characters, verifiable without state.
	signInWithXNonceRandomBytes = 8
	signInWithXNonceMacBytes    = 8
	// signInWithXMacContext keeps these MACs apart from the JWTs the same key signs.
	signInWithXMacContext = "x402-sign-in-with-x\n"
	// signInWithXClockSkew tolerates a signer whose clock runs ahead.
	signInWithXClockSkew = 30 * time.Second
)

// AbstractSignInWithXService holds what issuing and verifying share: the route's public URI and the nonce MAC.
type AbstractSignInWithXService struct {
	jwtSettings           *core_settings.JwtSettings
	gatewaySettings       *core_settings.GatewaySettings
	agentIdentitySettings *identity_settings.AgentIdentitySettings
	signInWithXSettings   *core_settings.SignInWithXSettings
}

func NewAbstractSignInWithXService(
	jwtSettings *core_settings.JwtSettings,
	gatewaySettings *core_settings.GatewaySettings,
	agentIdentitySettings *identity_settings.AgentIdentitySettings,
	signInWithXSettings *core_settings.SignInWithXSettings,
) *AbstractSignInWithXService {
	return &AbstractSignInWithXService{
		jwtSettings:           jwtSettings,
		gatewaySettings:       gatewaySettings,
		agentIdentitySettings: agentIdentitySettings,
		signInWithXSettings:   signInWithXSettings,
	}
}

// domain is the authority of the agent's public URL, which wallets show the signer.
func (s *AbstractSignInWithXService) domain() string {
	parsed, err := url.Parse(s.agentIdentitySettings.RuntimeUrl)
	if err != nil {
		return ""
	}
	return parsed.Host
}

// uri is the route as callers reach it, the same URL the agent card advertises.
func (s *AbstractSignInWithXService) uri(routePath string) string {
	return s.agentIdentitySettings.RuntimeUrl + s.gatewaySettings.PublicPrefix + routePath
}

// seal sets a nonce whose MAC binds every other field, so a proof can only echo what was issued.
func (s *AbstractSignInWithXService) seal(info *x402.SignInWithXInfo) error {
	random := make([]byte, signInWithXNonceRandomBytes)
	if _, err := rand.Read(random); err != nil {
		return fmt.Errorf("failed to draw a sign-in nonce: %w", err)
	}
	randomHex := hex.EncodeToString(random)
	mac, err := s.mac(*info, randomHex)
	if err != nil {
		return err
	}
	info.Nonce = randomHex + hex.EncodeToString(mac)
	return nil
}

func (s *AbstractSignInWithXService) isSealed(info *x402.SignInWithXInfo) bool {
	// Only the lowercase hex seal issues, so a case variant cannot pass as a second nonce.
	if len(info.Nonce) != 2*(signInWithXNonceRandomBytes+signInWithXNonceMacBytes) ||
		info.Nonce != strings.ToLower(info.Nonce) {
		return false
	}
	randomHex := info.Nonce[:2*signInWithXNonceRandomBytes]
	got, err := hex.DecodeString(info.Nonce[2*signInWithXNonceRandomBytes:])
	if err != nil {
		return false
	}
	if _, err := hex.DecodeString(randomHex); err != nil {
		return false
	}
	want, err := s.mac(*info, randomHex)
	return err == nil && hmac.Equal(got, want)
}

// mac covers the info with its nonce replaced by the random half.
func (s *AbstractSignInWithXService) mac(info x402.SignInWithXInfo, randomHex string) ([]byte, error) {
	info.Nonce = randomHex
	encoded, err := json.Marshal(info)
	if err != nil {
		return nil, fmt.Errorf("failed to encode sign-in info: %w", err)
	}
	hash := hmac.New(sha256.New, []byte(s.jwtSettings.SigningKey))
	hash.Write([]byte(signInWithXMacContext))
	hash.Write(encoded)
	return hash.Sum(nil)[:signInWithXNonceMacBytes], nil
}
