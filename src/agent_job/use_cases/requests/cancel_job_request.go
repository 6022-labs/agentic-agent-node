package requests

import (
	"strings"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/common/errors"
)

type CancelJobRequest struct {
	Id      string
	Kind    enums.JobKind
	OwnerId string
}

func (r *CancelJobRequest) ValidateAndSanitize() error {
	r.Id = strings.TrimSpace(r.Id)
	if r.Id == "" {
		return errors.NewValidationError("id", "cannot be empty")
	}
	if r.Kind == "" {
		return errors.NewValidationError("kind", "cannot be empty")
	}
	if strings.TrimSpace(r.OwnerId) == "" {
		return errors.NewValidationError("ownerId", "cannot be empty")
	}
	return nil
}
