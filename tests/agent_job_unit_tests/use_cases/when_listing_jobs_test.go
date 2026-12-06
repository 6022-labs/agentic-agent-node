package use_cases_test

import (
	"context"
	"errors"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/use_cases/responses"

	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/tests/agent_job_mocks/repositories_mocks"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/model_builders"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/repositories"
)

type WhenListingJobsTestingSuite struct {
	sut *use_cases.ListJobs

	mockJobRepository *repositories_mocks.MockJobRepositoryInterface
}

func WhenListingJobsBeforeEach(t *testing.T) *WhenListingJobsTestingSuite {
	mockController := gomock.NewController(t)
	mockJobRepository := repositories_mocks.NewMockJobRepositoryInterface(mockController)

	return &WhenListingJobsTestingSuite{
		sut:               use_cases.NewListJobs(mockJobRepository),
		mockJobRepository: mockJobRepository,
	}
}

func newListJobsRequest() *requests.ListJobsRequest {
	return &requests.ListJobsRequest{Kind: enums.JobKind("test"), OwnerId: "caller-1", Offset: 10, Limit: 5}
}

func TestWhenListingJobs(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("Given an invalid request", func(t *testing.T) {
		t.Parallel()

		cases := []struct {
			field  string
			mutate func(*requests.ListJobsRequest)
		}{
			{"kind", func(r *requests.ListJobsRequest) { r.Kind = "" }},
			{"ownerId", func(r *requests.ListJobsRequest) { r.OwnerId = "" }},
			{"offset", func(r *requests.ListJobsRequest) { r.Offset = -1 }},
			{"limit", func(r *requests.ListJobsRequest) { r.Limit = 0 }},
		}
		for _, c := range cases {
			t.Run("Should return a ValidationError on "+c.field+" without listing", func(t *testing.T) {
				t.Parallel()

				suite := WhenListingJobsBeforeEach(t)
				request := newListJobsRequest()
				c.mutate(request)

				_, err := suite.sut.Execute(ctx, request)

				assertJobValidationError(t, err, c.field)
			})
		}
	})

	t.Run("Given a filter on a conversation, a state and an update time", func(t *testing.T) {
		t.Parallel()

		updatedAfter := time.Date(2026, 12, 5, 10, 30, 0, 0, time.UTC)
		newRequest := func() *requests.ListJobsRequest {
			request := newListJobsRequest()
			request.ConversationId = lo.ToPtr("ctx-1")
			request.State = lo.ToPtr(enums.JobStateWorking)
			request.UpdatedAfter = &updatedAfter
			return request
		}
		filter := &repositories.JobOwnerFilter{
			Kind:           enums.JobKind("test"),
			OwnerId:        "caller-1",
			ConversationId: lo.ToPtr("ctx-1"),
			State:          lo.ToPtr(enums.JobStateWorking),
			UpdatedAfter:   &updatedAfter,
		}
		jobs := []models.Job{*model_builders.NewJobBuilder().WithId("job-1").Build()}

		t.Run("Should count and page the owner's jobs with that filter", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingJobsBeforeEach(t)
			suite.mockJobRepository.EXPECT().CountByOwner(ctx, filter).Return(int64(11), nil)
			suite.mockJobRepository.EXPECT().ListByOwner(ctx, filter, 10, 5).Return(jobs, nil)

			response, err := suite.sut.Execute(ctx, newRequest())

			assert.NoError(t, err)
			assert.Equal(t, []responses.JobResponse{*jobResponse(&jobs[0])}, response.Jobs)
			assert.Equal(t, int64(11), response.Total)
		})
	})

	t.Run("Given the count fails", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return an InternalError job_list_failed without listing", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingJobsBeforeEach(t)
			suite.mockJobRepository.EXPECT().CountByOwner(ctx, gomock.Any()).Return(int64(0), errors.New("db blew"))

			_, err := suite.sut.Execute(ctx, newListJobsRequest())

			assertJobInternalError(t, err, "job_list_failed")
		})
	})

	t.Run("Given the listing fails", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return an InternalError job_list_failed carrying the cause", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingJobsBeforeEach(t)
			suite.mockJobRepository.EXPECT().CountByOwner(ctx, gomock.Any()).Return(int64(1), nil)
			suite.mockJobRepository.EXPECT().
				ListByOwner(ctx, gomock.Any(), 10, 5).
				Return(nil, errors.New("db blew"))

			_, err := suite.sut.Execute(ctx, newListJobsRequest())

			assertJobInternalError(t, err, "job_list_failed")
		})
	})
}
