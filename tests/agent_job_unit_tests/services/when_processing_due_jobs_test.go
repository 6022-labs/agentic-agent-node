package services_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/models/enums"

	metrics_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_job/metrics/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/services"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/settings"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	metrics_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_job_mocks/metrics_mocks/interfaces_mocks"
	repositories_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_job_mocks/repositories_mocks"
	interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_job_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

type WhenProcessingDueJobsTestingSuite struct {
	sut *services.JobProcessorDaemon

	mockJobRepository *repositories_mocks.MockJobRepositoryInterface
	mockJobProcessor  *interfaces_mocks.MockJobProcessorInterface
	mockJobMetrics    *metrics_mocks.MockJobMetricsInterface
	mockJobAnnouncer  *interfaces_mocks.MockJobAnnouncerInterface
}

func WhenProcessingDueJobsBeforeEach(
	t *testing.T,
	jobProcessingSettings *settings.JobProcessingSettings,
) *WhenProcessingDueJobsTestingSuite {
	mockController := gomock.NewController(t)
	mockJobRepository := repositories_mocks.NewMockJobRepositoryInterface(mockController)
	mockJobProcessor := interfaces_mocks.NewMockJobProcessorInterface(mockController)
	mockJobProcessor.EXPECT().Kinds().Return([]enums.JobKind{testJobKind}).AnyTimes()
	mockJobMetrics := metrics_mocks.NewMockJobMetricsInterface(mockController)
	mockJobAnnouncer := interfaces_mocks.NewMockJobAnnouncerInterface(mockController)

	return &WhenProcessingDueJobsTestingSuite{
		sut: services.NewJobProcessorDaemon(
			zap.NewNop(),
			mockJobMetrics,
			jobProcessingSettings,
			mockJobProcessor,
			mockJobRepository,
			mockJobAnnouncer,
		),
		mockJobRepository: mockJobRepository,
		mockJobProcessor:  mockJobProcessor,
		mockJobMetrics:    mockJobMetrics,
		mockJobAnnouncer:  mockJobAnnouncer,
	}
}

func (s *WhenProcessingDueJobsTestingSuite) allowTicks() {
	s.mockJobMetrics.EXPECT().RecordDaemonTick(gomock.Any(), gomock.Any()).AnyTimes()
	s.mockJobAnnouncer.EXPECT().Announce().AnyTimes()
}

// claims makes ClaimNext return jobs in order, then nothing.
func (s *WhenProcessingDueJobsTestingSuite) claims(jobs ...*models.Job) {
	for _, job := range jobs {
		s.mockJobRepository.EXPECT().
			ClaimNext(gomock.Any(), []enums.JobKind{testJobKind}, gomock.Any()).
			Return(job, nil)
	}
	s.mockJobRepository.EXPECT().ClaimNext(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, nil).AnyTimes()
}

// processesUntil makes the processor wait for its ctx to end, then checks why it ended.
func (s *WhenProcessingDueJobsTestingSuite) processesUntil(t *testing.T, cause error) {
	s.mockJobProcessor.EXPECT().ProcessJob(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, _ *models.Job) error {
			<-ctx.Done()
			assert.ErrorIs(t, context.Cause(ctx), cause)
			return nil
		})
}

func (s *WhenProcessingDueJobsTestingSuite) run(ctx context.Context) {
	s.sut.Tick(ctx)
	s.sut.WaitForInFlight()
}

func TestWhenProcessingDueJobs(t *testing.T) {
	t.Parallel()

	t.Run("Given no due job", func(t *testing.T) {
		t.Parallel()

		t.Run("Should process nothing and record an idle tick", func(t *testing.T) {
			t.Parallel()

			suite := WhenProcessingDueJobsBeforeEach(t, newJobProcessingSettings())
			suite.mockJobRepository.EXPECT().ClaimNext(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, nil)
			suite.mockJobMetrics.EXPECT().RecordDaemonTick(gomock.Any(), metrics_interfaces.DaemonTickOutcomeIdle)
			suite.mockJobProcessor.EXPECT().ProcessJob(gomock.Any(), gomock.Any()).Times(0)

			suite.run(context.Background())
		})
	})

	t.Run("Given several due jobs and free slots", func(t *testing.T) {
		t.Parallel()

		t.Run("Should process them all from one tick", func(t *testing.T) {
			t.Parallel()

			suite := WhenProcessingDueJobsBeforeEach(t, newJobProcessingSettings())
			suite.mockJobAnnouncer.EXPECT().Announce().Times(3)
			suite.claims(newClaimedJob("a"), newClaimedJob("b"), newClaimedJob("c"))
			suite.mockJobMetrics.EXPECT().RecordDaemonTick(gomock.Any(), metrics_interfaces.DaemonTickOutcomeProcessed)
			suite.mockJobProcessor.EXPECT().ProcessJob(gomock.Any(), gomock.Any()).Return(nil).Times(3)

			suite.run(context.Background())
		})
	})

	t.Run("Given a job whose processing ends", func(t *testing.T) {
		t.Parallel()

		t.Run("Should wake the daemon to poll again", func(t *testing.T) {
			t.Parallel()

			suite := WhenProcessingDueJobsBeforeEach(t, newJobProcessingSettings())
			suite.mockJobMetrics.EXPECT().RecordDaemonTick(gomock.Any(), gomock.Any())
			suite.claims(newClaimedJob("a"))
			gomock.InOrder(
				suite.mockJobProcessor.EXPECT().ProcessJob(gomock.Any(), gomock.Any()).Return(nil),
				suite.mockJobAnnouncer.EXPECT().Announce(),
			)

			suite.run(context.Background())
		})
	})

	t.Run("Given a processor that could not store its outcome", func(t *testing.T) {
		t.Parallel()

		t.Run("Should free the job's slot", func(t *testing.T) {
			t.Parallel()

			jobProcessingSettings := newJobProcessingSettings()
			jobProcessingSettings.MaxConcurrentJobs = 1
			suite := WhenProcessingDueJobsBeforeEach(t, jobProcessingSettings)
			suite.allowTicks()
			suite.claims(newClaimedJob("a"), newClaimedJob("b"))
			suite.mockJobProcessor.EXPECT().ProcessJob(gomock.Any(), gomock.Any()).Return(errors.New("database down"))
			suite.mockJobProcessor.EXPECT().ProcessJob(gomock.Any(), gomock.Any()).Return(nil)

			suite.run(context.Background())
			suite.run(context.Background())
		})
	})

	t.Run("Given a running job whose lease another replica took", func(t *testing.T) {
		t.Parallel()

		t.Run("Should cancel its processing at that renewal, as lease lost", func(t *testing.T) {
			t.Parallel()

			const lease = 3 * time.Second
			jobProcessingSettings := newJobProcessingSettings()
			jobProcessingSettings.LeaseDuration = lease
			suite := WhenProcessingDueJobsBeforeEach(t, jobProcessingSettings)
			suite.allowTicks()
			suite.claims(newClaimedJob("a"))
			suite.mockJobRepository.EXPECT().RenewLease(gomock.Any(), gomock.Any(), lease).Return(nil, nil)
			started := time.Now()
			suite.processesUntil(t, apperrors.ErrJobLeaseLost)

			suite.run(context.Background())

			assert.Less(t, time.Since(started), lease/2)
		})
	})

	t.Run("Given a running job whose lease cannot be renewed", func(t *testing.T) {
		t.Parallel()

		t.Run("Should cancel its processing once the lease runs out, as lease lost", func(t *testing.T) {
			t.Parallel()

			jobProcessingSettings := newJobProcessingSettings()
			jobProcessingSettings.LeaseDuration = timedLease
			suite := WhenProcessingDueJobsBeforeEach(t, jobProcessingSettings)
			suite.allowTicks()
			suite.claims(newClaimedJob("a"))
			suite.mockJobRepository.EXPECT().RenewLease(gomock.Any(), gomock.Any(), timedLease).
				Return(nil, errors.New("database down")).AnyTimes()
			started := time.Now()
			suite.processesUntil(t, apperrors.ErrJobLeaseLost)

			suite.run(context.Background())

			assert.GreaterOrEqual(t, time.Since(started), timedLease*2/3)
		})
	})

	t.Run("Given a renewal that fails once, then succeeds", func(t *testing.T) {
		t.Parallel()

		t.Run("Should let the processing run past the first lease", func(t *testing.T) {
			t.Parallel()

			const lease = 2 * time.Second
			jobProcessingSettings := newJobProcessingSettings()
			jobProcessingSettings.LeaseDuration = lease
			suite := WhenProcessingDueJobsBeforeEach(t, jobProcessingSettings)
			suite.allowTicks()
			suite.claims(newClaimedJob("a"))
			suite.mockJobRepository.EXPECT().RenewLease(gomock.Any(), gomock.Any(), lease).
				Return(nil, errors.New("database blip"))
			suite.mockJobRepository.EXPECT().RenewLease(gomock.Any(), gomock.Any(), lease).
				Return(newClaimedJob("a"), nil).AnyTimes()
			suite.mockJobProcessor.EXPECT().ProcessJob(gomock.Any(), gomock.Any()).
				DoAndReturn(func(ctx context.Context, _ *models.Job) error {
					select {
					case <-ctx.Done():
						t.Error("the processing was ended although the lease was renewed")
					case <-time.After(lease + lease/4):
					}
					return nil
				})

			suite.run(context.Background())
		})
	})

	t.Run("Given a running job asked to cancel", func(t *testing.T) {
		t.Parallel()

		t.Run(
			"Should cancel its processing as cancel requested, and keep the lease until it returns",
			func(t *testing.T) {
				t.Parallel()

				jobProcessingSettings := newJobProcessingSettings()
				jobProcessingSettings.LeaseDuration = timedLease
				suite := WhenProcessingDueJobsBeforeEach(t, jobProcessingSettings)
				suite.allowTicks()
				suite.claims(newClaimedJob("a"))
				canceled := newClaimedJob("a")
				canceled.CancelRequested = true
				renewals := atomic.Int32{}
				suite.mockJobRepository.EXPECT().RenewLease(gomock.Any(), gomock.Any(), timedLease).
					DoAndReturn(func(context.Context, *models.Job, time.Duration) (*models.Job, error) {
						renewals.Add(1)
						return canceled, nil
					}).AnyTimes()
				suite.mockJobProcessor.EXPECT().ProcessJob(gomock.Any(), gomock.Any()).
					DoAndReturn(func(ctx context.Context, _ *models.Job) error {
						<-ctx.Done()
						assert.ErrorIs(t, context.Cause(ctx), apperrors.ErrJobCancelRequested)
						seen := renewals.Load()
						// Two renewals: one may already have been in flight.
						assert.Eventually(
							t,
							func() bool { return renewals.Load() >= seen+2 },
							3*timedLease,
							time.Millisecond,
						)
						return nil
					})

				suite.run(context.Background())
			},
		)
	})

	t.Run("Given the replica shuts down while a job runs", func(t *testing.T) {
		t.Parallel()

		t.Run("Should cancel its processing ctx without a lease or cancel cause", func(t *testing.T) {
			t.Parallel()

			suite := WhenProcessingDueJobsBeforeEach(t, newJobProcessingSettings())
			suite.allowTicks()
			suite.claims(newClaimedJob("a"))
			ctx, cancel := context.WithCancel(context.Background())
			suite.mockJobProcessor.EXPECT().ProcessJob(gomock.Any(), gomock.Any()).
				DoAndReturn(func(jobCtx context.Context, _ *models.Job) error {
					cancel()
					<-jobCtx.Done()
					assert.ErrorIs(t, context.Cause(jobCtx), context.Canceled)
					return nil
				})

			suite.run(ctx)
		})
	})

	t.Run("Given a job claimed as the replica shuts down", func(t *testing.T) {
		t.Parallel()

		t.Run(
			"Should finish the claim, then hand the processor an already canceled ctx",
			func(t *testing.T) {
				t.Parallel()

				suite := WhenProcessingDueJobsBeforeEach(t, newJobProcessingSettings())
				suite.allowTicks()
				ctx, cancel := context.WithCancel(context.Background())
				suite.mockJobRepository.EXPECT().ClaimNext(gomock.Cond(liveCtx), gomock.Any(), gomock.Any()).
					DoAndReturn(func(claimCtx context.Context, _ []enums.JobKind, _ time.Duration) (*models.Job, error) {
						cancel()
						assert.NoError(t, claimCtx.Err())
						return newClaimedJob("a"), nil
					})
				suite.mockJobProcessor.EXPECT().ProcessJob(gomock.Not(gomock.Cond(liveCtx)), gomock.Any()).Return(nil)

				suite.run(ctx)
			},
		)
	})

	t.Run("Given a claim that fails", func(t *testing.T) {
		t.Parallel()

		t.Run("Should record a failed tick and free its slot", func(t *testing.T) {
			t.Parallel()

			jobProcessingSettings := newJobProcessingSettings()
			jobProcessingSettings.MaxConcurrentJobs = 1
			suite := WhenProcessingDueJobsBeforeEach(t, jobProcessingSettings)
			suite.mockJobAnnouncer.EXPECT().Announce()
			suite.mockJobRepository.EXPECT().ClaimNext(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(nil, errors.New("database down"))
			suite.claims(newClaimedJob("a"))
			gomock.InOrder(
				suite.mockJobMetrics.EXPECT().
					RecordDaemonTick(gomock.Any(), metrics_interfaces.DaemonTickOutcomeFailed),
				suite.mockJobMetrics.EXPECT().
					RecordDaemonTick(gomock.Any(), metrics_interfaces.DaemonTickOutcomeProcessed),
			)
			suite.mockJobProcessor.EXPECT().ProcessJob(gomock.Any(), gomock.Any()).Return(nil)

			suite.run(context.Background())
			suite.run(context.Background())
		})
	})

	t.Run("Given a claim that fails after another succeeded in the same tick", func(t *testing.T) {
		t.Parallel()

		t.Run("Should record the tick as failed", func(t *testing.T) {
			t.Parallel()

			suite := WhenProcessingDueJobsBeforeEach(t, newJobProcessingSettings())
			suite.mockJobAnnouncer.EXPECT().Announce()
			suite.mockJobRepository.EXPECT().
				ClaimNext(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(newClaimedJob("a"), nil)
			suite.mockJobRepository.EXPECT().ClaimNext(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(nil, errors.New("database down"))
			suite.mockJobMetrics.EXPECT().RecordDaemonTick(gomock.Any(), metrics_interfaces.DaemonTickOutcomeFailed)
			suite.mockJobProcessor.EXPECT().ProcessJob(gomock.Any(), gomock.Any()).Return(nil)

			suite.run(context.Background())
		})
	})

	t.Run("Given every slot is busy", func(t *testing.T) {
		t.Parallel()

		t.Run("Should claim no further job until one frees", func(t *testing.T) {
			t.Parallel()

			jobProcessingSettings := newJobProcessingSettings()
			jobProcessingSettings.MaxConcurrentJobs = 1
			suite := WhenProcessingDueJobsBeforeEach(t, jobProcessingSettings)
			suite.mockJobAnnouncer.EXPECT().Announce().Times(2)
			suite.claims(newClaimedJob("a"), newClaimedJob("b"))
			gomock.InOrder(
				suite.mockJobMetrics.EXPECT().
					RecordDaemonTick(gomock.Any(), metrics_interfaces.DaemonTickOutcomeProcessed),
				suite.mockJobMetrics.EXPECT().
					RecordDaemonTick(gomock.Any(), metrics_interfaces.DaemonTickOutcomeSaturated),
				suite.mockJobMetrics.EXPECT().
					RecordDaemonTick(gomock.Any(), metrics_interfaces.DaemonTickOutcomeProcessed),
			)
			release := make(chan struct{})
			suite.mockJobProcessor.EXPECT().ProcessJob(gomock.Any(), gomock.Any()).
				DoAndReturn(func(context.Context, *models.Job) error {
					<-release
					return nil
				})
			suite.mockJobProcessor.EXPECT().ProcessJob(gomock.Any(), gomock.Any()).Return(nil)

			suite.sut.Tick(context.Background())
			suite.sut.Tick(context.Background())
			close(release)
			suite.sut.WaitForInFlight()
			suite.run(context.Background())
		})
	})
}
