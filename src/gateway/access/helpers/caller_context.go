package helpers

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/common/access"
	"github.com/6022-labs/agentic-agent-node/src/common/errors"
	common_helpers "github.com/6022-labs/agentic-agent-node/src/common/helpers"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/models"
)

type callerContextKey struct{}

// ContextWithCaller attaches the authenticated caller, whose id is also forwarded to the runtime.
func ContextWithCaller(ctx context.Context, caller *models.Caller) context.Context {
	return context.WithValue(common_helpers.ContextWithCallerId(ctx, caller.Id), callerContextKey{}, caller)
}

// CallerFromContext reports false on a request nobody authenticated.
func CallerFromContext(ctx context.Context) (*models.Caller, bool) {
	caller, ok := ctx.Value(callerContextKey{}).(*models.Caller)
	return caller, ok && caller != nil
}

// RequirePermission fails Forbidden unless the caller holds the permission; without a caller nothing is allowed.
func RequirePermission(ctx context.Context, scope access.Scope, level access.Level) error {
	if caller, ok := CallerFromContext(ctx); ok && caller.Permissions.Allows(scope, level) {
		return nil
	}
	return errors.NewForbiddenError(
		"permission_denied",
		"this needs "+level.String()+" access to "+scope.String(),
	)
}
