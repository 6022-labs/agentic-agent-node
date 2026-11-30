package services_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/services"
	repositories_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_job_mocks/repositories_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenPurgingFinishedJobsTestingSuite struct {
	sut *services.FinishedJobPurger

	mockJobRepository *repositories_mocks.MockJobRepositoryInterface
}

func WhenPurgingFinishedJobsBeforeEach(t *testing.T) *WhenPurgingFinishedJobsTestingSuite {
	mockJobRepository := repositories_mocks.NewMockJobRepositoryInterface(gomock.NewController(t))

	return &WhenPurgingFinishedJobsTestingSuite{
		sut:               services.NewFinishedJobPurger(mockJobRepository, newJobProcessingSettings()),
		mockJobRepository: mockJobRepository,
	}
}

func TestWhenPurgingFinishedJobs(t *testing.T) {
	t.Parallel()

	t.Run("Given a retention of one hour", func(t *testing.T) {
		t.Parallel()

		t.Run("Should delete the jobs finished more than an hour ago", func(t *testing.T) {
			t.Parallel()

			suite := WhenPurgingFinishedJobsBeforeEach(t)
			before := time.Now()
			suite.mockJobRepository.EXPECT().
				DeleteFinishedBefore(gomock.Any(), gomock.Cond(func(cutoff time.Time) bool {
					return !cutoff.Before(before.Add(-time.Hour)) && !cutoff.After(time.Now().Add(-time.Hour))
				})).
				Return(nil)

			assert.NoError(t, suite.sut.PurgeFinishedJobs(context.Background()))
		})
	})

	t.Run("Given a delete that fails", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return the repository error", func(t *testing.T) {
			t.Parallel()

			suite := WhenPurgingFinishedJobsBeforeEach(t)
			suite.mockJobRepository.EXPECT().
				DeleteFinishedBefore(gomock.Any(), gomock.Any()).
				Return(errors.New("database down"))

			assert.ErrorContains(t, suite.sut.PurgeFinishedJobs(context.Background()), "database down")
		})
	})
}
