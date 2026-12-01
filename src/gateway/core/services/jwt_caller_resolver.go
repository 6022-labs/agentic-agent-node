package services

import (
	"strings"

	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	core_interfaces "github.com/6022-labs/agentic-agent-node/src/gateway/core/services/interfaces"
)

const (
	bearerPrefix = "Bearer "
	// jwtCallerResolverPriority puts a console session ahead of any per-request proof.
	jwtCallerResolverPriority = 10
)

// JwtCallerResolver proves the caller by the bearer JWT the console signs in with; a session is never single-use.
type JwtCallerResolver struct {
	jwtValidator core_interfaces.JwtValidatorInterface
}

func NewJwtCallerResolver(jwtValidator core_interfaces.JwtValidatorInterface) *JwtCallerResolver {
	return &JwtCallerResolver{jwtValidator: jwtValidator}
}

func (r *JwtCallerResolver) Priority() int {
	return jwtCallerResolverPriority
}

func (r *JwtCallerResolver) Resolve(
	credentials *core_interfaces.CallerCredentials,
) (*core_interfaces.ResolvedCaller, error) {
	token, found := strings.CutPrefix(credentials.Authorization, bearerPrefix)
	token = strings.TrimSpace(token)
	if !found || len(token) == 0 {
		return nil, nil
	}
	address, err := r.jwtValidator.Verify(token)
	if err != nil {
		return nil, apperrors.NewUnauthorizedError("invalid_token", "the bearer token is invalid")
	}
	return &core_interfaces.ResolvedCaller{Address: address.Hex()}, nil
}
