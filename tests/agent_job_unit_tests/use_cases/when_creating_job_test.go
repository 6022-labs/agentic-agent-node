package use_cases_test

import (
	"context"
	"errors"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/use_cases/responses"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/use_cases/requests"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/tests/agent_job_mocks/repositories_mocks"
	interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_job_mocks/services_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/model_builders"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenCreatingJobTestingSuite struct {
	sut *use_cases.CreateJob

	mockJobRepository *repositories_mocks.MockJobRepositoryInterface
	mockJobAnnouncer  *interfaces_mocks.MockJobAnnouncerInterface
}

func WhenCreatingJobBeforeEach(t *testing.T) *WhenCreatingJobTestingSuite {
	mockController := gomock.NewController(t)
	mockJobRepository := repositories_mocks.NewMockJobRepositoryInterface(mockController)

	mockJobAnnouncer := interfaces_mocks.NewMockJobAnnouncerInterface(mockController)

	return &WhenCreatingJobTestingSuite{
		sut:               use_cases.NewCreateJob(mockJobRepository, mockJobAnnouncer),
		mockJobRepository: mockJobRepository,
		mockJobAnnouncer:  mockJobAnnouncer,
	}
}

// assertJobValidationError checks err is a ValidationError on field.
func assertJobValidationError(t *testing.T, err error, field string) {
	var validationErr *apperrors.ValidationError
	if assert.ErrorAs(t, err, &validationErr) {
		assert.Equal(t, field, validationErr.Field)
	}
}

// assertJobInternalError checks err is an InternalError with code, carrying the cause.
func assertJobInternalError(t *testing.T, err error, code string) {
	var internalErr *apperrors.InternalError
	if assert.ErrorAs(t, err, &internalErr) {
		assert.Equal(t, code, internalErr.Code)
		assert.ErrorContains(t, internalErr.Cause, "db blew")
	}
}

// jobResponse is what the use cases answer for job.
func jobResponse(job *models.Job) *responses.JobResponse {
	response := &responses.JobResponse{}
	response.FromJob(job)
	return response
}

func newCreateJobRequest() *requests.CreateJobRequest {
	return &requests.CreateJobRequest{
		Id:             " job-1 ",
		Kind:           enums.JobKind("test"),
		Input:          `{"a":1}`,
		OwnerId:        lo.ToPtr("caller-1"),
		ConversationId: lo.ToPtr("ctx-1"),
	}
}

func TestWhenCreatingJob(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("Given a request missing a field", func(t *testing.T) {
		t.Parallel()

		cases := []struct {
			field  string
			mutate func(*requests.CreateJobRequest)
		}{
			{"id", func(r *requests.CreateJobRequest) { r.Id = " " }},
			{"kind", func(r *requests.CreateJobRequest) { r.Kind = "" }},
			{"ownerId", func(r *requests.CreateJobRequest) { r.OwnerId = lo.ToPtr("  ") }},
			{"input", func(r *requests.CreateJobRequest) { r.Input = "not json" }},
		}
		for _, c := range cases {
			t.Run("Should return a ValidationError on "+c.field+" without storing a job", func(t *testing.T) {
				t.Parallel()

				suite := WhenCreatingJobBeforeEach(t)
				request := newCreateJobRequest()
				c.mutate(request)

				_, err := suite.sut.Execute(ctx, request)

				assertJobValidationError(t, err, c.field)
			})
		}
	})

	t.Run("Given a new job", func(t *testing.T) {
		t.Parallel()

		expected := &models.Job{
			Id:             "job-1",
			Kind:           enums.JobKind("test"),
			State:          enums.JobStateSubmitted,
			Input:          `{"a":1}`,
			OwnerId:        lo.ToPtr("caller-1"),
			ConversationId: lo.ToPtr("ctx-1"),
		}

		t.Run("Should store it submitted under its trimmed id and return it created", func(t *testing.T) {
			t.Parallel()

			suite := WhenCreatingJobBeforeEach(t)
			suite.mockJobRepository.EXPECT().CreateOnce(ctx, expected).Return(expected, true, nil)
			suite.mockJobAnnouncer.EXPECT().Announce()

			response, err := suite.sut.Execute(ctx, newCreateJobRequest())

			assert.NoError(t, err)
			assert.Equal(t, *jobResponse(expected), response.Job)
			assert.True(t, response.Created)
		})

		t.Run("Should announce it once stored", func(t *testing.T) {
			t.Parallel()

			suite := WhenCreatingJobBeforeEach(t)
			gomock.InOrder(
				suite.mockJobRepository.EXPECT().CreateOnce(ctx, expected).Return(expected, true, nil),
				suite.mockJobAnnouncer.EXPECT().Announce(),
			)

			_, err := suite.sut.Execute(ctx, newCreateJobRequest())

			assert.NoError(t, err)
		})
	})

	t.Run("Given the same owner's job of that kind already stored under the id", func(t *testing.T) {
		t.Parallel()

		stored := model_builders.NewJobBuilder().
			WithId("job-1").
			WithKind(enums.JobKind("test")).
			WithOwnerId("caller-1").
			Build()

		t.Run("Should return the stored job, not created", func(t *testing.T) {
			t.Parallel()

			suite := WhenCreatingJobBeforeEach(t)
			suite.mockJobRepository.EXPECT().CreateOnce(ctx, gomock.Any()).Return(stored, false, nil)

			response, err := suite.sut.Execute(ctx, newCreateJobRequest())

			assert.NoError(t, err)
			assert.Equal(t, *jobResponse(stored), response.Job)
			assert.False(t, response.Created)
		})

		t.Run("Should not announce it again", func(t *testing.T) {
			t.Parallel()

			suite := WhenCreatingJobBeforeEach(t)
			suite.mockJobRepository.EXPECT().CreateOnce(ctx, gomock.Any()).Return(stored, false, nil)
			suite.mockJobAnnouncer.EXPECT().Announce().Times(0)

			_, err := suite.sut.Execute(ctx, newCreateJobRequest())

			assert.NoError(t, err)
		})
	})

	t.Run("Given the id taken by another owner's or another kind's job", func(t *testing.T) {
		t.Parallel()

		taken := []struct {
			name string
			job  *models.Job
		}{
			{
				"another owner",
				model_builders.NewJobBuilder().WithId("job-1").WithKind("test").WithOwnerId("caller-2").Build(),
			},
			{
				"another kind",
				model_builders.NewJobBuilder().WithId("job-1").WithKind("other").WithOwnerId("caller-1").Build(),
			},
		}
		for _, c := range taken {
			t.Run("Should return a ConflictError job_id_taken, not the job, for "+c.name, func(t *testing.T) {
				t.Parallel()

				suite := WhenCreatingJobBeforeEach(t)
				suite.mockJobRepository.EXPECT().CreateOnce(ctx, gomock.Any()).Return(c.job, false, nil)

				response, err := suite.sut.Execute(ctx, newCreateJobRequest())

				assert.Nil(t, response)
				var conflictErr *apperrors.ConflictError
				if assert.ErrorAs(t, err, &conflictErr) {
					assert.Equal(t, "job_id_taken", conflictErr.Code)
				}
			})
		}
	})

	t.Run("Given the store fails", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return an InternalError job_create_failed carrying the cause", func(t *testing.T) {
			t.Parallel()

			suite := WhenCreatingJobBeforeEach(t)
			suite.mockJobRepository.EXPECT().CreateOnce(ctx, gomock.Any()).Return(nil, false, errors.New("db blew"))

			_, err := suite.sut.Execute(ctx, newCreateJobRequest())

			assertJobInternalError(t, err, "job_create_failed")
		})
	})
}
