package requests

import (
	"strings"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/repositories"
	"github.com/6022-labs/agentic-agent-node/src/common/errors"
)

// ListJobsRequest pages one owner's jobs of a kind; nil fields match all.
type ListJobsRequest struct {
	Kind           enums.JobKind
	OwnerId        string
	ConversationId *string
	State          *enums.JobState
	UpdatedAfter   *time.Time
	Offset         int
	Limit          int
}

func (r *ListJobsRequest) ValidateAndSanitize() error {
	if r.Kind == "" {
		return errors.NewValidationError("kind", "cannot be empty")
	}
	if strings.TrimSpace(r.OwnerId) == "" {
		return errors.NewValidationError("ownerId", "cannot be empty")
	}
	if r.Offset < 0 {
		return errors.NewValidationError("offset", "cannot be negative")
	}
	if r.Limit <= 0 {
		return errors.NewValidationError("limit", "must be positive")
	}
	return nil
}

func (r *ListJobsRequest) ToJobOwnerFilter() *repositories.JobOwnerFilter {
	return &repositories.JobOwnerFilter{
		Kind:           r.Kind,
		OwnerId:        r.OwnerId,
		ConversationId: r.ConversationId,
		State:          r.State,
		UpdatedAfter:   r.UpdatedAfter,
	}
}
