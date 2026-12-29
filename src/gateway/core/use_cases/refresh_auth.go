package use_cases

import (
	"context"
	"errors"
	"time"

	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/models"
	access_interfaces "github.com/6022-labs/agentic-agent-node/src/gateway/access/services/interfaces"
	gateway_interfaces "github.com/6022-labs/agentic-agent-node/src/gateway/core/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/gateway/core/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway/core/use_cases/responses"
)

// refreshReuseGrace lets concurrent tabs spend the same token without tripping reuse detection.
const refreshReuseGrace = 30 * time.Second

var (
	ErrRefreshTokenMissing = errors.New("refresh token missing")
	ErrRefreshTokenInvalid = errors.New("refresh token invalid or expired")
	ErrSessionRevoked      = errors.New("session revoked")
	ErrRefreshTokenReused  = errors.New("refresh token reused; session revoked")
)

type RefreshAuth struct {
	refreshTokenManager gateway_interfaces.RefreshTokenManagerInterface
	refreshSessionStore gateway_interfaces.RefreshSessionStoreInterface
	accessClient        access_interfaces.AccessClientInterface
	jwtIssuer           gateway_interfaces.JwtIssuerInterface
	now                 func() time.Time
}

func NewRefreshAuth(
	refreshTokenManager gateway_interfaces.RefreshTokenManagerInterface,
	refreshSessionStore gateway_interfaces.RefreshSessionStoreInterface,
	accessClient access_interfaces.AccessClientInterface,
	jwtIssuer gateway_interfaces.JwtIssuerInterface,
) *RefreshAuth {
	return &RefreshAuth{
		refreshTokenManager: refreshTokenManager,
		refreshSessionStore: refreshSessionStore,
		accessClient:        accessClient,
		jwtIssuer:           jwtIssuer,
		now:                 time.Now,
	}
}

func (u *RefreshAuth) Execute(
	ctx context.Context,
	req *requests.RefreshTokenRequest,
) (*responses.RefreshAuthResponse, error) {
	if req.RefreshToken == "" {
		return nil, apperrors.NewUnauthorizedError("refresh_token_missing", ErrRefreshTokenMissing.Error())
	}
	claims, err := u.refreshTokenManager.Parse(req.RefreshToken)
	if err != nil {
		return nil, apperrors.NewUnauthorizedError("refresh_token_invalid", ErrRefreshTokenInvalid.Error())
	}
	// Resolved before spending so a transient failure never burns the token.
	_, err = u.accessClient.GetCallerAccess(ctx, &models.ExternalGetCallerAccessPayload{
		Address: claims.Address.Hex(),
	})
	if err != nil {
		var unauthorizedError *apperrors.UnauthorizedError
		if errors.As(err, &unauthorizedError) {
			u.refreshSessionStore.Revoke(claims.SessionId, claims.SessionExpiresAt)
		}
		return nil, err
	}
	// Checked after the access check so a concurrent logout is not missed.
	if u.refreshSessionStore.IsRevoked(claims.SessionId) {
		return nil, apperrors.NewUnauthorizedError("session_revoked", ErrSessionRevoked.Error())
	}

	successorId, err := u.refreshTokenManager.NewTokenId()
	if err != nil {
		return nil, apperrors.NewInternalError("refresh_failed", err)
	}
	now := u.now()
	earlier, spent := u.refreshSessionStore.Spend(
		claims.SessionId,
		claims.TokenId,
		gateway_interfaces.SpentRefreshToken{SuccessorId: successorId, SpentAt: now},
		claims.SessionExpiresAt,
	)
	if !spent {
		if now.Sub(earlier.SpentAt) > refreshReuseGrace {
			u.refreshSessionStore.Revoke(claims.SessionId, claims.SessionExpiresAt)
			return nil, apperrors.NewUnauthorizedError("refresh_token_reused", ErrRefreshTokenReused.Error())
		}
		successorId = earlier.SuccessorId
	}

	token, expiresAt, err := u.jwtIssuer.Issue(claims.Address, claims.SessionId, claims.SessionExpiresAt)
	if err != nil {
		return nil, apperrors.NewInternalError("refresh_failed", err)
	}
	refreshToken, err := u.refreshTokenManager.Reissue(claims, successorId)
	if err != nil {
		return nil, apperrors.NewInternalError("refresh_failed", err)
	}
	return &responses.RefreshAuthResponse{
		Token:            token,
		ExpiresAt:        expiresAt,
		RefreshToken:     refreshToken.Token,
		RefreshExpiresAt: refreshToken.ExpiresAt,
	}, nil
}
