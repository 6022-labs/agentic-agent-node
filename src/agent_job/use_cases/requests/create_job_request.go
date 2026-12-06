package requests

import (
	"encoding/json"
	"strings"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/samber/lo"
)

type CreateJobRequest struct {
	Id             string
	Kind           enums.JobKind
	Input          string
	OwnerId        *string
	ConversationId *string
}

func (r *CreateJobRequest) ValidateAndSanitize() error {
	r.Id = strings.TrimSpace(r.Id)
	if r.Id == "" {
		return errors.NewValidationError("id", "cannot be empty")
	}
	if r.Kind == "" {
		return errors.NewValidationError("kind", "cannot be empty")
	}
	if r.OwnerId != nil {
		r.OwnerId = lo.ToPtr(strings.TrimSpace(*r.OwnerId))
		if *r.OwnerId == "" {
			return errors.NewValidationError("ownerId", "cannot be blank")
		}
	}
	if !json.Valid([]byte(r.Input)) {
		return errors.NewValidationError("input", "must be JSON")
	}
	return nil
}

func (r *CreateJobRequest) ToJob() *models.Job {
	return &models.Job{
		Id:             r.Id,
		Kind:           r.Kind,
		State:          enums.JobStateSubmitted,
		Input:          r.Input,
		OwnerId:        r.OwnerId,
		ConversationId: r.ConversationId,
	}
}
