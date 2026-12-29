package use_cases

import (
	"context"
	"errors"

	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/models"
	access_interfaces "github.com/6022-labs/agentic-agent-node/src/gateway/access/services/interfaces"
	gateway_interfaces "github.com/6022-labs/agentic-agent-node/src/gateway/core/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/gateway/core/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway/core/use_cases/responses"
	"github.com/ethereum/go-ethereum/common"
)

// Sentinel errors let tests assert on the domain reason; transport adapters
// only care about the outcome (Unauthorized, Unavailable, ...).
var (
	ErrChallengeNotFound = errors.New("challenge not found or expired")
	ErrSignatureMismatch = errors.New("signature does not match address")
)

type VerifyAuth struct {
	nonceStore          gateway_interfaces.NonceStoreInterface
	siweMessageBuilder  gateway_interfaces.SiweMessageBuilderInterface
	signatureVerifier   gateway_interfaces.SignatureVerifierInterface
	accessClient        access_interfaces.AccessClientInterface
	jwtIssuer           gateway_interfaces.JwtIssuerInterface
	refreshTokenManager gateway_interfaces.RefreshTokenManagerInterface
}

func NewVerifyAuth(
	nonceStore gateway_interfaces.NonceStoreInterface,
	siweMessageBuilder gateway_interfaces.SiweMessageBuilderInterface,
	signatureVerifier gateway_interfaces.SignatureVerifierInterface,
	accessClient access_interfaces.AccessClientInterface,
	jwtIssuer gateway_interfaces.JwtIssuerInterface,
	refreshTokenManager gateway_interfaces.RefreshTokenManagerInterface,
) *VerifyAuth {
	return &VerifyAuth{
		nonceStore:          nonceStore,
		siweMessageBuilder:  siweMessageBuilder,
		signatureVerifier:   signatureVerifier,
		accessClient:        accessClient,
		jwtIssuer:           jwtIssuer,
		refreshTokenManager: refreshTokenManager,
	}
}

func (u *VerifyAuth) Execute(
	ctx context.Context,
	req *requests.VerifyAuthRequest,
) (*responses.VerifyAuthResponse, error) {
	if err := req.ValidateAndSanitize(); err != nil {
		return nil, err
	}

	claimed := common.HexToAddress(req.Address)
	entry := u.nonceStore.Consume(claimed)
	if entry == nil {
		return nil, apperrors.NewUnauthorizedError("challenge_not_found", ErrChallengeNotFound.Error())
	}

	message := u.siweMessageBuilder.Build(claimed, entry.ChainId, entry.Nonce, entry.IssuedAt, entry.ExpiresAt)
	recovered, err := u.signatureVerifier.Recover(message, req.Signature)
	if err != nil {
		return nil, apperrors.NewInternalError("verify_failed", err)
	}
	if recovered != claimed {
		return nil, apperrors.NewUnauthorizedError("signature_mismatch", ErrSignatureMismatch.Error())
	}

	if _, err := u.accessClient.GetCallerAccess(ctx, &models.ExternalGetCallerAccessPayload{
		Address: claimed.Hex(),
	}); err != nil {
		return nil, err
	}

	refreshToken, err := u.refreshTokenManager.Issue(claimed)
	if err != nil {
		return nil, apperrors.NewInternalError("verify_failed", err)
	}
	token, expiresAt, err := u.jwtIssuer.Issue(claimed, refreshToken.SessionId, refreshToken.SessionExpiresAt)
	if err != nil {
		return nil, apperrors.NewInternalError("verify_failed", err)
	}
	return &responses.VerifyAuthResponse{
		Token:            token,
		ExpiresAt:        expiresAt,
		RefreshToken:     refreshToken.Token,
		RefreshExpiresAt: refreshToken.ExpiresAt,
	}, nil
}
