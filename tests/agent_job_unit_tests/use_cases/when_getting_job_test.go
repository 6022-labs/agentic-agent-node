package use_cases_test

import (
	"context"
	"errors"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/tests/agent_job_mocks/repositories_mocks"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/model_builders"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenGettingJobTestingSuite struct {
	sut *use_cases.GetJob

	mockJobRepository *repositories_mocks.MockJobRepositoryInterface
}

func WhenGettingJobBeforeEach(t *testing.T) *WhenGettingJobTestingSuite {
	mockController := gomock.NewController(t)
	mockJobRepository := repositories_mocks.NewMockJobRepositoryInterface(mockController)

	return &WhenGettingJobTestingSuite{
		sut:               use_cases.NewGetJob(mockJobRepository),
		mockJobRepository: mockJobRepository,
	}
}

func newGetJobRequest() *requests.GetJobRequest {
	return &requests.GetJobRequest{Id: " job-1 ", Kind: enums.JobKind("test"), OwnerId: "caller-1"}
}

func TestWhenGettingJob(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("Given a request missing a field", func(t *testing.T) {
		t.Parallel()

		cases := []struct {
			field  string
			mutate func(*requests.GetJobRequest)
		}{
			{"id", func(r *requests.GetJobRequest) { r.Id = "" }},
			{"kind", func(r *requests.GetJobRequest) { r.Kind = "" }},
			{"ownerId", func(r *requests.GetJobRequest) { r.OwnerId = " " }},
		}
		for _, c := range cases {
			t.Run("Should return a ValidationError on "+c.field+" without looking the job up", func(t *testing.T) {
				t.Parallel()

				suite := WhenGettingJobBeforeEach(t)
				request := newGetJobRequest()
				c.mutate(request)

				_, err := suite.sut.Execute(ctx, request)

				assertJobValidationError(t, err, c.field)
			})
		}
	})

	t.Run("Given the owner's job of that kind", func(t *testing.T) {
		t.Parallel()

		job := model_builders.NewJobBuilder().WithId("job-1").WithKind(enums.JobKind("test")).Build()

		t.Run("Should return it, read by its trimmed id", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingJobBeforeEach(t)
			suite.mockJobRepository.EXPECT().GetByOwner(ctx, "job-1", "caller-1").Return(job, nil)

			response, err := suite.sut.Execute(ctx, newGetJobRequest())

			assert.NoError(t, err)
			assert.Equal(t, jobResponse(job), response.Job)
		})
	})

	t.Run("Given the owner's job of another kind", func(t *testing.T) {
		t.Parallel()

		job := model_builders.NewJobBuilder().WithId("job-1").WithKind(enums.JobKind("other")).Build()

		t.Run("Should return no job", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingJobBeforeEach(t)
			suite.mockJobRepository.EXPECT().GetByOwner(ctx, "job-1", "caller-1").Return(job, nil)

			response, err := suite.sut.Execute(ctx, newGetJobRequest())

			assert.NoError(t, err)
			assert.Nil(t, response.Job)
		})
	})

	t.Run("Given no job of the owner under the id", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return no job", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingJobBeforeEach(t)
			suite.mockJobRepository.EXPECT().GetByOwner(ctx, "job-1", "caller-1").Return(nil, nil)

			response, err := suite.sut.Execute(ctx, newGetJobRequest())

			assert.NoError(t, err)
			assert.Nil(t, response.Job)
		})
	})

	t.Run("Given the lookup fails", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return an InternalError job_lookup_failed carrying the cause", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingJobBeforeEach(t)
			suite.mockJobRepository.EXPECT().GetByOwner(ctx, "job-1", "caller-1").Return(nil, errors.New("db blew"))

			_, err := suite.sut.Execute(ctx, newGetJobRequest())

			assertJobInternalError(t, err, "job_lookup_failed")
		})
	})
}
