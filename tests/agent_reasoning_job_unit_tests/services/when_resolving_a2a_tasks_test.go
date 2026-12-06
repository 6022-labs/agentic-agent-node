package services_test

import (
	"context"
	"errors"
	"testing"

	job_enums "github.com/6022-labs/agentic-agent-node/src/agent_job/models/enums"
	job_requests "github.com/6022-labs/agentic-agent-node/src/agent_job/use_cases/requests"
	job_responses "github.com/6022-labs/agentic-agent-node/src/agent_job/use_cases/responses"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning_job/services"
	job_use_cases_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_job_mocks/use_cases_mocks"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/model_builders"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

const a2aTaskJobInput = `{"inputs":[{"role":"user","content":"hello"}]}`

type WhenResolvingA2ATasksTestingSuite struct {
	sut *services.A2ATaskResolver

	mockCreateJob *job_use_cases_mocks.MockCreateJobInterface
	mockGetJob    *job_use_cases_mocks.MockGetJobInterface
	mockListJobs  *job_use_cases_mocks.MockListJobsInterface
	mockCancelJob *job_use_cases_mocks.MockCancelJobInterface
}

func WhenResolvingA2ATasksBeforeEach(t *testing.T) *WhenResolvingA2ATasksTestingSuite {
	mockController := gomock.NewController(t)
	mockCreateJob := job_use_cases_mocks.NewMockCreateJobInterface(mockController)
	mockGetJob := job_use_cases_mocks.NewMockGetJobInterface(mockController)
	mockListJobs := job_use_cases_mocks.NewMockListJobsInterface(mockController)
	mockCancelJob := job_use_cases_mocks.NewMockCancelJobInterface(mockController)

	return &WhenResolvingA2ATasksTestingSuite{
		sut:           services.NewA2ATaskResolver(mockCreateJob, mockGetJob, mockListJobs, mockCancelJob),
		mockCreateJob: mockCreateJob,
		mockGetJob:    mockGetJob,
		mockListJobs:  mockListJobs,
		mockCancelJob: mockCancelJob,
	}
}

func a2aTaskJob() *job_responses.JobResponse {
	job := &job_responses.JobResponse{}
	job.FromJob(model_builders.NewJobBuilder().
		WithId("job-1").
		WithKind(job_enums.JobKindA2ATask).
		WithOwnerId("caller-1").
		WithConversationId("ctx-1").
		WithInput(a2aTaskJobInput).
		Build())
	return job
}

func TestWhenResolvingA2ATasks(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	getRequest := &job_requests.GetJobRequest{Id: "job-1", Kind: job_enums.JobKindA2ATask, OwnerId: "caller-1"}

	t.Run("Given no a2a_task job of the owner under the id", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return no task", func(t *testing.T) {
			t.Parallel()

			suite := WhenResolvingA2ATasksBeforeEach(t)
			suite.mockGetJob.EXPECT().Execute(ctx, getRequest).Return(&job_responses.GetJobResponse{}, nil)

			task, err := suite.sut.Get(ctx, "job-1", "caller-1")

			assert.NoError(t, err)
			assert.Nil(t, task)
		})
	})

	t.Run("Given the owner's a2a_task job under the id", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return it as an A2A task", func(t *testing.T) {
			t.Parallel()

			suite := WhenResolvingA2ATasksBeforeEach(t)
			suite.mockGetJob.EXPECT().
				Execute(ctx, getRequest).
				Return(&job_responses.GetJobResponse{Job: a2aTaskJob()}, nil)

			task, err := suite.sut.Get(ctx, "job-1", "caller-1")

			assert.NoError(t, err)
			if assert.NotNil(t, task) {
				assert.Equal(t, "job-1", task.Id)
				assert.Equal(t, "caller-1", task.OwnerId)
				assert.Equal(t, "ctx-1", task.ConversationId)
			}
		})
	})

	t.Run("Given the lookup fails", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return the use case's error", func(t *testing.T) {
			t.Parallel()

			suite := WhenResolvingA2ATasksBeforeEach(t)
			suite.mockGetJob.EXPECT().Execute(ctx, getRequest).Return(nil, errors.New("db blew"))

			_, err := suite.sut.Get(ctx, "job-1", "caller-1")

			assert.ErrorContains(t, err, "db blew")
		})
	})

	t.Run("Given a new A2A task", func(t *testing.T) {
		t.Parallel()

		task := &interfaces.A2ATask{
			Id:             "job-1",
			OwnerId:        "caller-1",
			ConversationId: "ctx-1",
			Input: interfaces.A2ATaskInput{
				Inputs: []interfaces.A2ATaskMessage{{Role: "user", Content: "hello"}},
			},
		}
		createRequest := &job_requests.CreateJobRequest{
			Id:             "job-1",
			Kind:           job_enums.JobKindA2ATask,
			Input:          a2aTaskJobInput,
			OwnerId:        lo.ToPtr("caller-1"),
			ConversationId: lo.ToPtr("ctx-1"),
		}

		t.Run("Should create it as an a2a_task job and return what is stored", func(t *testing.T) {
			t.Parallel()

			suite := WhenResolvingA2ATasksBeforeEach(t)
			suite.mockCreateJob.EXPECT().
				Execute(ctx, createRequest).
				Return(&job_responses.CreateJobResponse{Job: *a2aTaskJob(), Created: true}, nil)

			stored, created, err := suite.sut.CreateOnce(ctx, task)

			assert.NoError(t, err)
			assert.True(t, created)
			if assert.NotNil(t, stored) {
				assert.Equal(t, "job-1", stored.Id)
			}
		})

		t.Run("Should return the use case's error when creating fails", func(t *testing.T) {
			t.Parallel()

			suite := WhenResolvingA2ATasksBeforeEach(t)
			suite.mockCreateJob.EXPECT().Execute(ctx, createRequest).Return(nil, errors.New("db blew"))

			_, _, err := suite.sut.CreateOnce(ctx, task)

			assert.ErrorContains(t, err, "db blew")
		})
	})

	t.Run("Given a filter", func(t *testing.T) {
		t.Parallel()

		filter := &interfaces.A2ATaskFilter{
			OwnerId: "caller-1",
			State:   lo.ToPtr(interfaces.A2ATaskStateWorking),
			Offset:  10,
			Limit:   5,
		}
		listRequest := &job_requests.ListJobsRequest{
			Kind:    job_enums.JobKindA2ATask,
			OwnerId: "caller-1",
			State:   lo.ToPtr(job_enums.JobStateWorking),
			Offset:  10,
			Limit:   5,
		}

		t.Run("Should list the owner's a2a_task jobs as tasks with their total", func(t *testing.T) {
			t.Parallel()

			suite := WhenResolvingA2ATasksBeforeEach(t)
			suite.mockListJobs.EXPECT().
				Execute(ctx, listRequest).
				Return(&job_responses.ListJobsResponse{Jobs: []job_responses.JobResponse{*a2aTaskJob()}, Total: 11}, nil)

			tasks, total, err := suite.sut.List(ctx, filter)

			assert.NoError(t, err)
			if assert.Len(t, tasks, 1) {
				assert.Equal(t, "job-1", tasks[0].Id)
			}
			assert.Equal(t, int64(11), total)
		})

		t.Run("Should return an error when a job's input is not JSON", func(t *testing.T) {
			t.Parallel()

			suite := WhenResolvingA2ATasksBeforeEach(t)
			broken := a2aTaskJob()
			broken.Input = "not json"
			suite.mockListJobs.EXPECT().
				Execute(ctx, listRequest).
				Return(&job_responses.ListJobsResponse{Jobs: []job_responses.JobResponse{*broken}, Total: 1}, nil)

			_, _, err := suite.sut.List(ctx, filter)

			assert.ErrorContains(t, err, "read job job-1 input")
		})
	})

	t.Run("Given a cancel request", func(t *testing.T) {
		t.Parallel()

		t.Run("Should cancel the owner's a2a_task job and report whether it was", func(t *testing.T) {
			t.Parallel()

			suite := WhenResolvingA2ATasksBeforeEach(t)
			suite.mockCancelJob.EXPECT().
				Execute(ctx, &job_requests.CancelJobRequest{Id: "job-1", Kind: job_enums.JobKindA2ATask, OwnerId: "caller-1"}).
				Return(&job_responses.CancelJobResponse{Canceled: true}, nil)

			canceled, err := suite.sut.RequestCancel(ctx, "job-1", "caller-1")

			assert.NoError(t, err)
			assert.True(t, canceled)
		})

		t.Run("Should return the use case's error when canceling fails", func(t *testing.T) {
			t.Parallel()

			suite := WhenResolvingA2ATasksBeforeEach(t)
			suite.mockCancelJob.EXPECT().Execute(ctx, gomock.Any()).Return(nil, errors.New("db blew"))

			_, err := suite.sut.RequestCancel(ctx, "job-1", "caller-1")

			assert.ErrorContains(t, err, "db blew")
		})
	})
}
