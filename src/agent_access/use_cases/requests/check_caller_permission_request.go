package requests

import (
	"github.com/6022-labs/agentic-agent-node/src/common/access"
	"github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/helpers"
)

type CheckCallerPermissionRequest struct {
	CallerId string
	Scope    access.Scope
	Level    access.Level
}

func (r *CheckCallerPermissionRequest) ValidateAndSanitize() error {
	r.CallerId = helpers.NormalizeCallerId(r.CallerId)
	if !helpers.IsCallerId(r.CallerId) {
		return errors.NewValidationError("callerId", "is required")
	}
	return nil
}
