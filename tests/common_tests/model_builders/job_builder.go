package model_builders

import (
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/models/enums"
	"github.com/go-faker/faker/v4"
	"github.com/google/uuid"
)

type JobBuilder struct {
	id              string
	kind            enums.JobKind
	state           enums.JobState
	runAfter        time.Time
	input           string
	attempts        int
	cancelRequested bool
	leaseId         *string
	ownerId         *string
	conversationId  *string
	result          *string
	errorMessage    *string
	finishedAt      *time.Time
}

func NewJobBuilder() *JobBuilder {
	return &JobBuilder{
		id:    uuid.NewString(),
		kind:  enums.JobKind(faker.Word()),
		state: enums.JobStateSubmitted,
		input: `{"n":1}`,
	}
}

func (b *JobBuilder) WithId(id string) *JobBuilder {
	b.id = id
	return b
}

func (b *JobBuilder) WithKind(kind enums.JobKind) *JobBuilder {
	b.kind = kind
	return b
}

func (b *JobBuilder) WithState(state enums.JobState) *JobBuilder {
	b.state = state
	return b
}

func (b *JobBuilder) WithRunAfter(runAfter time.Time) *JobBuilder {
	b.runAfter = runAfter
	return b
}

func (b *JobBuilder) WithInput(input string) *JobBuilder {
	b.input = input
	return b
}

func (b *JobBuilder) WithAttempts(attempts int) *JobBuilder {
	b.attempts = attempts
	return b
}

func (b *JobBuilder) WithCancelRequested() *JobBuilder {
	b.cancelRequested = true
	return b
}

func (b *JobBuilder) WithLeaseId(leaseId string) *JobBuilder {
	b.leaseId = &leaseId
	return b
}

func (b *JobBuilder) WithOwnerId(ownerId string) *JobBuilder {
	b.ownerId = &ownerId
	return b
}

func (b *JobBuilder) WithConversationId(conversationId string) *JobBuilder {
	b.conversationId = &conversationId
	return b
}

func (b *JobBuilder) WithResult(result string) *JobBuilder {
	b.result = &result
	return b
}

func (b *JobBuilder) WithError(errorMessage string) *JobBuilder {
	b.errorMessage = &errorMessage
	return b
}

func (b *JobBuilder) WithFinishedAt(finishedAt time.Time) *JobBuilder {
	b.finishedAt = &finishedAt
	return b
}

func (b *JobBuilder) Build() *models.Job {
	return &models.Job{
		Id:              b.id,
		Kind:            b.kind,
		State:           b.state,
		RunAfter:        b.runAfter,
		Input:           b.input,
		Attempts:        b.attempts,
		CancelRequested: b.cancelRequested,
		LeaseId:         b.leaseId,
		OwnerId:         b.ownerId,
		ConversationId:  b.conversationId,
		Result:          b.result,
		Error:           b.errorMessage,
		FinishedAt:      b.finishedAt,
	}
}
