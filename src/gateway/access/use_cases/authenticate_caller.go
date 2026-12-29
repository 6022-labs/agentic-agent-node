package use_cases

import (
	"context"
	"strings"

	"github.com/6022-labs/agentic-agent-node/src/common/access"
	"github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/models"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/use_cases/requests"
	core_interfaces "github.com/6022-labs/agentic-agent-node/src/gateway/core/services/interfaces"
)

const bearerPrefix = "Bearer "

// AuthenticateCaller proves a session token or an API key, then reads its access, so a removed grant stops at once.
type AuthenticateCaller struct {
	jwtValidator core_interfaces.JwtValidatorInterface
	accessClient interfaces.AccessClientInterface
}

func NewAuthenticateCaller(
	jwtValidator core_interfaces.JwtValidatorInterface,
	accessClient interfaces.AccessClientInterface,
) *AuthenticateCaller {
	return &AuthenticateCaller{jwtValidator: jwtValidator, accessClient: accessClient}
}

func (u *AuthenticateCaller) Execute(
	ctx context.Context,
	request *requests.AuthenticateCallerRequest,
) (*models.Caller, error) {
	credential, err := u.credentialOf(request.Authorization)
	if err != nil {
		return nil, err
	}
	resolved, err := u.accessClient.GetCallerAccess(ctx, credential)
	if err != nil {
		return nil, err
	}
	return &models.Caller{
		Id:          resolved.CallerId,
		Kind:        resolved.Kind,
		Role:        resolved.Role,
		Permissions: resolved.Permissions,
		Minted:      resolved.Minted,
	}, nil
}

func (u *AuthenticateCaller) credentialOf(authorization string) (*models.ExternalGetCallerAccessPayload, error) {
	if len(authorization) == 0 {
		return nil, errors.NewUnauthorizedError("missing_authorization", "Authorization header is required")
	}
	token, isBearer := strings.CutPrefix(authorization, bearerPrefix)
	if !isBearer {
		return nil, errors.NewUnauthorizedError("invalid_authorization", "Authorization must use Bearer scheme")
	}
	token = strings.TrimSpace(token)
	if len(token) == 0 {
		return nil, errors.NewUnauthorizedError("missing_token", "bearer token is empty")
	}
	if strings.HasPrefix(token, access.ApiKeyPrefix) {
		return &models.ExternalGetCallerAccessPayload{ApiKey: token}, nil
	}
	address, err := u.jwtValidator.Verify(token)
	if err != nil {
		return nil, errors.NewUnauthorizedError("invalid_token", err.Error())
	}
	return &models.ExternalGetCallerAccessPayload{Address: address.Hex()}, nil
}
