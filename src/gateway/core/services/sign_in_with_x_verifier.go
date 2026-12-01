package services

import (
	"strings"
	"time"

	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/helpers"
	"github.com/6022-labs/agentic-agent-node/src/common/x402"
	core_interfaces "github.com/6022-labs/agentic-agent-node/src/gateway/core/services/interfaces"
	core_settings "github.com/6022-labs/agentic-agent-node/src/gateway/core/settings"
	identity_settings "github.com/6022-labs/agentic-agent-node/src/gateway/identity/settings"
	"github.com/ethereum/go-ethereum/common"
)

// SignInWithXVerifier admits only proofs of challenges this gateway issued; EIP-1271/6492 wallets are out of scope.
type SignInWithXVerifier struct {
	*AbstractSignInWithXService

	signatureVerifier core_interfaces.SignatureVerifierInterface
}

func NewSignInWithXVerifier(
	jwtSettings *core_settings.JwtSettings,
	gatewaySettings *core_settings.GatewaySettings,
	agentIdentitySettings *identity_settings.AgentIdentitySettings,
	signInWithXSettings *core_settings.SignInWithXSettings,
	signatureVerifier core_interfaces.SignatureVerifierInterface,
) *SignInWithXVerifier {
	return &SignInWithXVerifier{
		AbstractSignInWithXService: NewAbstractSignInWithXService(
			jwtSettings,
			gatewaySettings,
			agentIdentitySettings,
			signInWithXSettings,
		),
		signatureVerifier: signatureVerifier,
	}
}

func (v *SignInWithXVerifier) Verify(routePath string, header string) (*core_interfaces.SignInWithXIdentity, error) {
	proof, err := x402.DecodeSignInWithXProof(header)
	if err != nil {
		return nil, v.refuse("invalid_siwx_malformed_signature", "the sign-in-with-x header is not base64 JSON")
	}
	if !strings.EqualFold(proof.Domain, v.domain()) {
		return nil, v.refuse("invalid_siwx_domain_mismatch", "the proof names another domain")
	}
	if proof.Uri != v.uri(routePath) {
		return nil, v.refuse("invalid_siwx_uri_mismatch", "the proof names another uri")
	}

	now := time.Now()
	expiresAt, err := v.checkValidity(&proof.SignInWithXInfo, now)
	if err != nil {
		return nil, err
	}

	chainId, err := v.checkChain(proof)
	if err != nil {
		return nil, err
	}
	if !v.isSealed(&proof.SignInWithXInfo) {
		return nil, v.refuse("invalid_siwx_nonce", "the proof answers no challenge this agent issued")
	}

	if !helpers.IsEthAddress(proof.Address) || !helpers.IsEthSignature(proof.Signature) {
		return nil, v.refuse("invalid_siwx_malformed_signature", "the proof's address or signature is malformed")
	}
	message := x402.BuildSignInWithXMessage(&proof.SignInWithXInfo, proof.Address, chainId)
	signer, err := v.signatureVerifier.Recover(message, proof.Signature)
	if err != nil || signer != common.HexToAddress(proof.Address) {
		return nil, v.refuse("invalid_siwx_signature", "the proof's signature does not match its address")
	}

	return &core_interfaces.SignInWithXIdentity{
		Address:   signer.Hex(),
		Nonce:     proof.Nonce,
		ExpiresAt: expiresAt,
	}, nil
}

// checkValidity returns the proof's expiry; the nonce MAC later proves the gateway issued these times.
func (v *SignInWithXVerifier) checkValidity(info *x402.SignInWithXInfo, now time.Time) (time.Time, error) {
	issuedAt, err := time.Parse(time.RFC3339, info.IssuedAt)
	if err != nil {
		return time.Time{}, v.refuse("invalid_siwx_issued_at", "issuedAt is not an RFC 3339 time")
	}
	if issuedAt.After(now.Add(signInWithXClockSkew)) {
		return time.Time{}, v.refuse("invalid_siwx_issued_at_in_future", "issuedAt is in the future")
	}
	maxAge := v.signInWithXSettings.ChallengeTtl() + signInWithXClockSkew
	if now.Sub(issuedAt) > maxAge {
		return time.Time{}, v.refuse("invalid_siwx_issued_at_too_old", "issuedAt is too old")
	}

	expiresAt, err := time.Parse(time.RFC3339, info.ExpirationTime)
	if err != nil {
		return time.Time{}, v.refuse("invalid_siwx_expiration_time", "expirationTime is not an RFC 3339 time")
	}
	if !now.Before(expiresAt) {
		return time.Time{}, v.refuse("invalid_siwx_expired", "the proof has expired")
	}

	if len(info.NotBefore) == 0 {
		return expiresAt, nil
	}
	notBefore, err := time.Parse(time.RFC3339, info.NotBefore)
	if err != nil {
		return time.Time{}, v.refuse("invalid_siwx_not_before", "notBefore is not an RFC 3339 time")
	}
	if now.Add(signInWithXClockSkew).Before(notBefore) {
		return time.Time{}, v.refuse("invalid_siwx_not_yet_valid", "the proof is not valid yet")
	}
	return expiresAt, nil
}

// checkChain admits eip155 chains signed with eip191 only; Solana is out of scope.
func (v *SignInWithXVerifier) checkChain(proof *x402.SignInWithXProof) (uint64, error) {
	if !strings.HasPrefix(proof.ChainId, helpers.Caip2Eip155Prefix) || proof.Type != x402.SignInWithXTypeEip191 {
		return 0, v.refuse("invalid_siwx_unsupported_chain", "only eip155 chains signed with eip191 are supported")
	}
	chainId, err := helpers.ParseCaip2(proof.ChainId)
	if err != nil {
		return 0, v.refuse("invalid_siwx_chain_id", "chainId is not a CAIP-2 eip155 identifier")
	}
	return chainId, nil
}

func (v *SignInWithXVerifier) refuse(code string, message string) error {
	return apperrors.NewUnauthorizedError(code, message)
}
