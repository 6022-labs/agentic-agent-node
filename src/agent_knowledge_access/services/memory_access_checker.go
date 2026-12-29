package services

import (
	"context"

	access_use_cases "github.com/6022-labs/agentic-agent-node/src/agent_access/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/common/access"
)

// MemoryAccessChecker answers from the caller's memory permission.
type MemoryAccessChecker struct {
	checkCallerPermission access_use_cases.CheckCallerPermissionInterface
}

func NewMemoryAccessChecker(
	checkCallerPermission access_use_cases.CheckCallerPermissionInterface,
) *MemoryAccessChecker {
	return &MemoryAccessChecker{checkCallerPermission: checkCallerPermission}
}

func (c *MemoryAccessChecker) CanReadAll(ctx context.Context, callerId string) (bool, error) {
	return c.check(ctx, callerId, access.LevelRead)
}

func (c *MemoryAccessChecker) CanWriteAll(ctx context.Context, callerId string) (bool, error) {
	return c.check(ctx, callerId, access.LevelWrite)
}

func (c *MemoryAccessChecker) check(ctx context.Context, callerId string, level access.Level) (bool, error) {
	response, err := c.checkCallerPermission.Execute(ctx, &requests.CheckCallerPermissionRequest{
		CallerId: callerId,
		Scope:    access.ScopeMemory,
		Level:    level,
	})
	if err != nil {
		return false, err
	}
	return response.Allowed, nil
}
