package services_test

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/models/enums"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/services"
	metrics_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_job_mocks/metrics_mocks/interfaces_mocks"
	repositories_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_job_mocks/repositories_mocks"
	interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_job_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

type WhenStartingJobProcessorDaemonTestingSuite struct {
	mockJobRepository *repositories_mocks.MockJobRepositoryInterface
	mockJobProcessor  *interfaces_mocks.MockJobProcessorInterface
	mockJobMetrics    *metrics_mocks.MockJobMetricsInterface
}

func WhenStartingJobProcessorDaemonBeforeEach(t *testing.T) *WhenStartingJobProcessorDaemonTestingSuite {
	mockController := gomock.NewController(t)

	return &WhenStartingJobProcessorDaemonTestingSuite{
		mockJobRepository: repositories_mocks.NewMockJobRepositoryInterface(mockController),
		mockJobProcessor:  interfaces_mocks.NewMockJobProcessorInterface(mockController),
		mockJobMetrics:    metrics_mocks.NewMockJobMetricsInterface(mockController),
	}
}

func (s *WhenStartingJobProcessorDaemonTestingSuite) newSut(
	lease time.Duration,
	kinds ...enums.JobKind,
) *services.JobProcessorDaemon {
	s.mockJobProcessor.EXPECT().Kinds().Return(kinds).AnyTimes()
	jobProcessingSettings := newJobProcessingSettings()
	jobProcessingSettings.TickInterval = time.Millisecond
	jobProcessingSettings.LeaseDuration = lease
	return services.NewJobProcessorDaemon(
		zap.NewNop(),
		s.mockJobMetrics,
		jobProcessingSettings,
		s.mockJobProcessor,
		s.mockJobRepository,
	)
}

func TestWhenStartingJobProcessorDaemon(t *testing.T) {
	t.Parallel()

	t.Run("Given a job kind to process", func(t *testing.T) {
		t.Parallel()

		t.Run("Should poll for jobs repeatedly", func(t *testing.T) {
			t.Parallel()

			suite := WhenStartingJobProcessorDaemonBeforeEach(t)
			sut := suite.newSut(time.Minute, testJobKind)
			suite.mockJobMetrics.EXPECT().RecordDaemonTick(gomock.Any(), gomock.Any()).AnyTimes()
			claims := atomic.Int32{}
			suite.mockJobRepository.EXPECT().
				ClaimNext(gomock.Any(), []enums.JobKind{testJobKind}, gomock.Any()).
				DoAndReturn(func(context.Context, []enums.JobKind, time.Duration) (*models.Job, error) {
					claims.Add(1)
					return nil, nil
				}).
				AnyTimes()

			sut.Start(context.Background())
			defer sut.Stop()

			assert.Eventually(t, func() bool { return claims.Load() >= 2 }, time.Second, time.Millisecond)
		})
	})

	t.Run("Given no job kind to process", func(t *testing.T) {
		t.Parallel()

		t.Run("Should not poll for jobs", func(t *testing.T) {
			t.Parallel()

			suite := WhenStartingJobProcessorDaemonBeforeEach(t)
			sut := suite.newSut(time.Minute)

			sut.Start(context.Background())
			time.Sleep(100 * time.Millisecond)
			sut.Stop()
		})
	})
}
