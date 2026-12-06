package services

import (
	"context"
	stderrors "errors"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_job_reasoning/mappers"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"go.uber.org/zap"
)

// A2ATaskJobHandler runs a2a_task jobs; the error it returns is what the task's caller reads.
type A2ATaskJobHandler struct {
	logger        *zap.Logger
	handleA2ATask use_cases.HandleA2ATaskInterface
	mapper        mappers.A2ATaskJobMapper
}

func NewA2ATaskJobHandler(
	logger *zap.Logger,
	handleA2ATask use_cases.HandleA2ATaskInterface,
) *A2ATaskJobHandler {
	return &A2ATaskJobHandler{
		logger:        logger,
		handleA2ATask: handleA2ATask,
	}
}

func (h *A2ATaskJobHandler) Kind() enums.JobKind {
	return enums.JobKindA2ATask
}

func (h *A2ATaskJobHandler) Handle(ctx context.Context, job *models.Job) (string, error) {
	request, err := h.mapper.ToHandleA2ATaskRequest(job)
	if err != nil {
		return "", h.callerError(job, apperrors.NewInternalError("a2a_task_unreadable", err))
	}

	response, err := h.handleA2ATask.Execute(ctx, request)
	if err != nil {
		return "", h.callerError(job, err)
	}
	encoded, err := h.mapper.ToResultJson(response)
	if err != nil {
		return "", h.callerError(job, apperrors.NewInternalError("a2a_task_result_unencodable", err))
	}
	return encoded, nil
}

// callerError logs err and returns only its caller text: a cause may name internal hosts.
func (h *A2ATaskJobHandler) callerError(job *models.Job, err error) error {
	h.logger.Warn("A2A task failed", zap.String("jobId", job.Id), zap.Error(err))
	return stderrors.New(h.callerMessage(err))
}

// callerMessage reads err's own type only: a wrapped cause may name internal hosts.
func (h *A2ATaskJobHandler) callerMessage(err error) string {
	switch typed := err.(type) {
	case *apperrors.ValidationError:
		return typed.Error()
	case *apperrors.BadRequestError:
		return typed.Message
	case *apperrors.ConflictError:
		return typed.Message
	case *apperrors.NotFoundError:
		return typed.Message
	case *apperrors.UnavailableError:
		return typed.Message
	case *apperrors.PaymentRequiredError:
		return typed.Message
	default:
		return apperrors.InternalErrorMessage
	}
}
