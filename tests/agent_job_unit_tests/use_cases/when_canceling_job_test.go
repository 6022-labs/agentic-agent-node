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

type WhenCancelingJobTestingSuite struct {
	sut *use_cases.CancelJob

	mockJobRepository *repositories_mocks.MockJobRepositoryInterface
}

func WhenCancelingJobBeforeEach(t *testing.T) *WhenCancelingJobTestingSuite {
	mockController := gomock.NewController(t)
	mockJobRepository := repositories_mocks.NewMockJobRepositoryInterface(mockController)

	return &WhenCancelingJobTestingSuite{
		sut:               use_cases.NewCancelJob(mockJobRepository),
		mockJobRepository: mockJobRepository,
	}
}

func newCancelJobRequest() *requests.CancelJobRequest {
	return &requests.CancelJobRequest{Id: " job-1 ", Kind: enums.JobKind("test"), OwnerId: "caller-1"}
}

func TestWhenCancelingJob(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	ownedJob := model_builders.NewJobBuilder().WithId("job-1").WithKind(enums.JobKind("test")).Build()

	t.Run("Given a request missing a field", func(t *testing.T) {
		t.Parallel()

		cases := []struct {
			field  string
			mutate func(*requests.CancelJobRequest)
		}{
			{"id", func(r *requests.CancelJobRequest) { r.Id = " " }},
			{"kind", func(r *requests.CancelJobRequest) { r.Kind = "" }},
			{"ownerId", func(r *requests.CancelJobRequest) { r.OwnerId = "" }},
		}
		for _, c := range cases {
			t.Run("Should return a ValidationError on "+c.field+" without canceling", func(t *testing.T) {
				t.Parallel()

				suite := WhenCancelingJobBeforeEach(t)
				request := newCancelJobRequest()
				c.mutate(request)

				_, err := suite.sut.Execute(ctx, request)

				assertJobValidationError(t, err, c.field)
			})
		}
	})

	t.Run("Given the owner's job of that kind that can still be canceled", func(t *testing.T) {
		t.Parallel()

		t.Run("Should request the cancel by its trimmed id and report it canceled", func(t *testing.T) {
			t.Parallel()

			suite := WhenCancelingJobBeforeEach(t)
			suite.mockJobRepository.EXPECT().GetByOwner(ctx, "job-1", "caller-1").Return(ownedJob, nil)
			suite.mockJobRepository.EXPECT().RequestCancel(ctx, "job-1").Return(true, nil)

			response, err := suite.sut.Execute(ctx, newCancelJobRequest())

			assert.NoError(t, err)
			assert.True(t, response.Canceled)
		})
	})

	t.Run("Given the owner's finished job", func(t *testing.T) {
		t.Parallel()

		t.Run("Should report it not canceled", func(t *testing.T) {
			t.Parallel()

			suite := WhenCancelingJobBeforeEach(t)
			suite.mockJobRepository.EXPECT().GetByOwner(ctx, "job-1", "caller-1").Return(ownedJob, nil)
			suite.mockJobRepository.EXPECT().RequestCancel(ctx, "job-1").Return(false, nil)

			response, err := suite.sut.Execute(ctx, newCancelJobRequest())

			assert.NoError(t, err)
			assert.False(t, response.Canceled)
		})
	})

	t.Run("Given a job the owner does not have", func(t *testing.T) {
		t.Parallel()

		t.Run("Should report it not canceled without canceling", func(t *testing.T) {
			t.Parallel()

			suite := WhenCancelingJobBeforeEach(t)
			suite.mockJobRepository.EXPECT().GetByOwner(ctx, "job-1", "caller-1").Return(nil, nil)

			response, err := suite.sut.Execute(ctx, newCancelJobRequest())

			assert.NoError(t, err)
			assert.False(t, response.Canceled)
		})
	})

	t.Run("Given the owner's job of another kind", func(t *testing.T) {
		t.Parallel()

		other := model_builders.NewJobBuilder().WithId("job-1").WithKind(enums.JobKind("other")).Build()

		t.Run("Should report it not canceled without canceling", func(t *testing.T) {
			t.Parallel()

			suite := WhenCancelingJobBeforeEach(t)
			suite.mockJobRepository.EXPECT().GetByOwner(ctx, "job-1", "caller-1").Return(other, nil)

			response, err := suite.sut.Execute(ctx, newCancelJobRequest())

			assert.NoError(t, err)
			assert.False(t, response.Canceled)
		})
	})

	t.Run("Given the lookup fails", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return an InternalError job_cancel_failed carrying the cause", func(t *testing.T) {
			t.Parallel()

			suite := WhenCancelingJobBeforeEach(t)
			suite.mockJobRepository.EXPECT().GetByOwner(ctx, "job-1", "caller-1").Return(nil, errors.New("db blew"))

			_, err := suite.sut.Execute(ctx, newCancelJobRequest())

			assertJobInternalError(t, err, "job_cancel_failed")
		})
	})

	t.Run("Given the cancel fails", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return an InternalError job_cancel_failed carrying the cause", func(t *testing.T) {
			t.Parallel()

			suite := WhenCancelingJobBeforeEach(t)
			suite.mockJobRepository.EXPECT().GetByOwner(ctx, "job-1", "caller-1").Return(ownedJob, nil)
			suite.mockJobRepository.EXPECT().RequestCancel(ctx, "job-1").Return(false, errors.New("db blew"))

			_, err := suite.sut.Execute(ctx, newCancelJobRequest())

			assertJobInternalError(t, err, "job_cancel_failed")
		})
	})
}
