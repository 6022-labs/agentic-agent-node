package common_tests

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/common/access"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/helpers"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/models"
)

// ContextWithPermission is a request context whose authenticated wallet holds that one permission.
func ContextWithPermission(scope access.Scope, level access.Level) context.Context {
	return helpers.ContextWithCaller(context.Background(), &models.Caller{
		Id:          RandomEthAddress().Hex(),
		Permissions: access.Permissions{scope: level},
		Minted:      true,
	})
}

// ContextLackingPermission is a request context allowed everything but that permission.
func ContextLackingPermission(scope access.Scope, level access.Level) context.Context {
	permissions := access.NewFullPermissions()
	delete(permissions, scope)
	if level == access.LevelWrite {
		permissions[scope] = access.LevelRead
	}
	return helpers.ContextWithCaller(context.Background(), &models.Caller{
		Id:          RandomEthAddress().Hex(),
		Permissions: permissions,
		Minted:      true,
	})
}
