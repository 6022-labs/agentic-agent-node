package services_test

import (
	"context"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/services"
	metrics_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_job_mocks/metrics_mocks/interfaces_mocks"
	repositories_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_job_mocks/repositories_mocks"
	interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_job_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

type WhenStoppingJobProcessorDaemonTestingSuite struct {
	mockJobRepository *repositories_mocks.MockJobRepositoryInterface
	mockJobProcessor  *interfaces_mocks.MockJobProcessorInterface
	mockJobMetrics    *metrics_mocks.MockJobMetricsInterface
	mockJobAnnouncer  *interfaces_mocks.MockJobAnnouncerInterface
}

func WhenStoppingJobProcessorDaemonBeforeEach(t *testing.T) *WhenStoppingJobProcessorDaemonTestingSuite {
	mockController := gomock.NewController(t)

	return &WhenStoppingJobProcessorDaemonTestingSuite{
		mockJobRepository: repositories_mocks.NewMockJobRepositoryInterface(mockController),
		mockJobProcessor:  interfaces_mocks.NewMockJobProcessorInterface(mockController),
		mockJobMetrics:    metrics_mocks.NewMockJobMetricsInterface(mockController),
		mockJobAnnouncer:  interfaces_mocks.NewMockJobAnnouncerInterface(mockController),
	}
}

func (s *WhenStoppingJobProcessorDaemonTestingSuite) newSut(
	lease time.Duration,
	kinds ...enums.JobKind,
) *services.JobProcessorDaemon {
	s.mockJobProcessor.EXPECT().Kinds().Return(kinds).AnyTimes()
	s.mockJobAnnouncer.EXPECT().Announce().AnyTimes()
	s.mockJobAnnouncer.EXPECT().Announced().Return(nil).AnyTimes()
	jobProcessingSettings := newJobProcessingSettings()
	jobProcessingSettings.LeaseDuration = lease
	return services.NewJobProcessorDaemon(
		zap.NewNop(),
		s.mockJobMetrics,
		jobProcessingSettings,
		s.mockJobProcessor,
		s.mockJobRepository,
		s.mockJobAnnouncer,
	)
}

// The cases that start the daemon run in a synctest bubble, so its polls and lease renewals follow a fake clock.
func TestWhenStoppingJobProcessorDaemon(t *testing.T) {
	t.Parallel()

	t.Run("Given a job in flight", func(t *testing.T) {
		t.Parallel()

		t.Run("Should cancel its processing and wait for it to return", func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				suite := WhenStoppingJobProcessorDaemonBeforeEach(t)
				sut := suite.newSut(time.Minute, testJobKind)
				suite.mockJobMetrics.EXPECT().RecordDaemonTick(gomock.Any(), gomock.Any()).AnyTimes()
				suite.mockJobRepository.EXPECT().
					ClaimNext(gomock.Any(), gomock.Any(), gomock.Any()).
					Return(newClaimedJob("a"), nil)
				suite.mockJobRepository.EXPECT().
					ClaimNext(gomock.Any(), gomock.Any(), gomock.Any()).
					Return(nil, nil).
					AnyTimes()
				running := make(chan struct{})
				returned := atomic.Bool{}
				suite.mockJobProcessor.EXPECT().ProcessJob(gomock.Any(), gomock.Any()).
					DoAndReturn(func(ctx context.Context, _ *models.Job) error {
						close(running)
						<-ctx.Done()
						time.Sleep(10 * time.Millisecond)
						returned.Store(true)
						return nil
					})

				sut.Start(context.Background())
				<-running
				sut.Stop()

				assert.True(t, returned.Load())
			})
		})
	})

	t.Run("Given a job whose processing drains slowly", func(t *testing.T) {
		t.Parallel()

		t.Run("Should keep renewing its lease until the processing returns", func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				suite := WhenStoppingJobProcessorDaemonBeforeEach(t)
				sut := suite.newSut(timedLease, testJobKind)
				suite.mockJobMetrics.EXPECT().RecordDaemonTick(gomock.Any(), gomock.Any()).AnyTimes()
				suite.mockJobRepository.EXPECT().
					ClaimNext(gomock.Any(), gomock.Any(), gomock.Any()).
					Return(newClaimedJob("a"), nil)
				suite.mockJobRepository.EXPECT().
					ClaimNext(gomock.Any(), gomock.Any(), gomock.Any()).
					Return(nil, nil).
					AnyTimes()
				renewals := atomic.Int32{}
				suite.mockJobRepository.EXPECT().RenewLease(gomock.Any(), gomock.Any(), timedLease).
					DoAndReturn(func(context.Context, *models.Job, time.Duration) (*models.Job, error) {
						renewals.Add(1)
						return newClaimedJob("a"), nil
					}).AnyTimes()
				running := make(chan struct{})
				suite.mockJobProcessor.EXPECT().ProcessJob(gomock.Any(), gomock.Any()).
					DoAndReturn(func(ctx context.Context, _ *models.Job) error {
						close(running)
						<-ctx.Done()
						seen := renewals.Load()
						// Two renewals: one may already have been in flight.
						deadline := time.Now().Add(3 * timedLease)
						for renewals.Load() < seen+2 && time.Now().Before(deadline) {
							time.Sleep(time.Millisecond)
						}
						if renewals.Load() < seen+2 {
							t.Error("the lease was not renewed while the work wound down")
						}
						return nil
					})
				sut.Start(context.Background())
				<-running
				sut.Stop()
			})
		})
	})

	t.Run("Given a daemon stopped twice", func(t *testing.T) {
		t.Parallel()

		t.Run("Should not tick after the first stop", func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				suite := WhenStoppingJobProcessorDaemonBeforeEach(t)
				sut := suite.newSut(time.Minute, testJobKind)
				suite.mockJobMetrics.EXPECT().RecordDaemonTick(gomock.Any(), gomock.Any()).AnyTimes()
				claims := atomic.Int32{}
				suite.mockJobRepository.EXPECT().
					ClaimNext(gomock.Any(), gomock.Any(), gomock.Any()).
					DoAndReturn(func(context.Context, []enums.JobKind, time.Duration) (*models.Job, error) {
						claims.Add(1)
						return nil, nil
					}).
					AnyTimes()
				sut.Start(context.Background())
				time.Sleep(1500 * time.Millisecond)
				sut.Stop()
				stoppedAt := claims.Load()

				sut.Stop()

				time.Sleep(time.Minute)
				assert.Equal(t, stoppedAt, claims.Load())
			})
		})
	})

	t.Run("Given a daemon never started", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return at once", func(t *testing.T) {
			t.Parallel()

			suite := WhenStoppingJobProcessorDaemonBeforeEach(t)
			sut := suite.newSut(time.Minute, testJobKind)
			stopped := make(chan struct{})

			go func() {
				sut.Stop()
				close(stopped)
			}()

			select {
			case <-stopped:
			case <-time.After(time.Second):
				t.Error("Stop blocked on a daemon never started")
			}
		})
	})

}
