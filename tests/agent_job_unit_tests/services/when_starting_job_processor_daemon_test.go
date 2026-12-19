package services_test

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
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
	mockJobAnnouncer  *interfaces_mocks.MockJobAnnouncerInterface
}

func WhenStartingJobProcessorDaemonBeforeEach(t *testing.T) *WhenStartingJobProcessorDaemonTestingSuite {
	mockController := gomock.NewController(t)

	return &WhenStartingJobProcessorDaemonTestingSuite{
		mockJobRepository: repositories_mocks.NewMockJobRepositoryInterface(mockController),
		mockJobProcessor:  interfaces_mocks.NewMockJobProcessorInterface(mockController),
		mockJobMetrics:    metrics_mocks.NewMockJobMetricsInterface(mockController),
		mockJobAnnouncer:  interfaces_mocks.NewMockJobAnnouncerInterface(mockController),
	}
}

func (s *WhenStartingJobProcessorDaemonTestingSuite) newSut(kinds ...enums.JobKind) *services.JobProcessorDaemon {
	s.mockJobProcessor.EXPECT().Kinds().Return(kinds).AnyTimes()
	jobProcessingSettings := newJobProcessingSettings()
	jobProcessingSettings.MaxTickInterval = 10 * time.Second
	return services.NewJobProcessorDaemon(
		zap.NewNop(),
		s.mockJobMetrics,
		jobProcessingSettings,
		s.mockJobProcessor,
		s.mockJobRepository,
		s.mockJobAnnouncer,
	)
}

// expectClaims expects a claim without a job at each offset from now, and no other.
func (s *WhenStartingJobProcessorDaemonTestingSuite) expectClaims(t *testing.T, err error, offsets ...time.Duration) {
	startedAt := time.Now()
	for _, offset := range offsets {
		s.mockJobRepository.EXPECT().
			ClaimNext(gomock.Any(), []enums.JobKind{testJobKind}, gomock.Any()).
			DoAndReturn(func(context.Context, []enums.JobKind, time.Duration) (*models.Job, error) {
				assert.Equal(t, offset, time.Since(startedAt))
				return nil, err
			})
	}
}

// Each case runs in a synctest bubble, so the polling schedule is checked on a fake clock.
func TestWhenStartingJobProcessorDaemon(t *testing.T) {
	t.Parallel()

	t.Run("Given no job kind to process", func(t *testing.T) {
		t.Parallel()

		t.Run("Should not poll for jobs", func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				suite := WhenStartingJobProcessorDaemonBeforeEach(t)
				sut := suite.newSut()

				sut.Start(context.Background())
				time.Sleep(time.Minute)
				sut.Stop()
			})
		})
	})

	t.Run("Given no due job", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenStartingJobProcessorDaemonTestingSuite) {
			suite.mockJobMetrics.EXPECT().RecordDaemonTick(gomock.Any(), gomock.Any()).AnyTimes()
			suite.mockJobAnnouncer.EXPECT().Announced().Return(nil).AnyTimes()
		}

		t.Run("Should multiply the interval between polls by 4 up to the maximum", func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				suite := WhenStartingJobProcessorDaemonBeforeEach(t)
				initSuite(suite)
				sut := suite.newSut(testJobKind)
				suite.expectClaims(t, nil, 1*time.Second, 5*time.Second, 15*time.Second, 25*time.Second)

				sut.Start(context.Background())
				time.Sleep(26 * time.Second)
				sut.Stop()
			})
		})
	})

	t.Run("Given a claim that fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenStartingJobProcessorDaemonTestingSuite) {
			suite.mockJobMetrics.EXPECT().RecordDaemonTick(gomock.Any(), gomock.Any()).AnyTimes()
			suite.mockJobAnnouncer.EXPECT().Announced().Return(nil).AnyTimes()
		}

		t.Run("Should keep polling at the shortest interval", func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				suite := WhenStartingJobProcessorDaemonBeforeEach(t)
				initSuite(suite)
				sut := suite.newSut(testJobKind)
				suite.expectClaims(t, errors.New("db blew"), 1*time.Second, 2*time.Second, 3*time.Second)

				sut.Start(context.Background())
				time.Sleep(3500 * time.Millisecond)
				sut.Stop()
			})
		})
	})

	t.Run("Given a job announced between two polls", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenStartingJobProcessorDaemonTestingSuite) chan struct{} {
			announced := make(chan struct{}, 1)
			suite.mockJobMetrics.EXPECT().RecordDaemonTick(gomock.Any(), gomock.Any()).AnyTimes()
			suite.mockJobAnnouncer.EXPECT().Announced().Return(announced).AnyTimes()
			return announced
		}

		t.Run("Should poll immediately", func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				suite := WhenStartingJobProcessorDaemonBeforeEach(t)
				announced := initSuite(suite)
				sut := suite.newSut(testJobKind)
				suite.expectClaims(t, nil, 1*time.Second, 5*time.Second, 7*time.Second)

				sut.Start(context.Background())
				time.Sleep(7 * time.Second)
				announced <- struct{}{}
				time.Sleep(500 * time.Millisecond)
				sut.Stop()
			})
		})

		t.Run("Should restart from the shortest interval", func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				suite := WhenStartingJobProcessorDaemonBeforeEach(t)
				announced := initSuite(suite)
				sut := suite.newSut(testJobKind)
				suite.expectClaims(
					t, nil,
					1*time.Second, 5*time.Second, 7*time.Second, 8*time.Second, 12*time.Second,
				)

				sut.Start(context.Background())
				time.Sleep(7 * time.Second)
				announced <- struct{}{}
				time.Sleep(6 * time.Second)
				sut.Stop()
			})
		})
	})
}
