package services_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"unicode/utf8"

	metrics_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_job/metrics/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/services"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/services/interfaces"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	metrics_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_job_mocks/metrics_mocks/interfaces_mocks"
	repositories_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_job_mocks/repositories_mocks"
	interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_job_mocks/services_mocks/interfaces_mocks"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

type WhenProcessingJobTestingSuite struct {
	sut *services.JobProcessor

	mockJobHandler    *interfaces_mocks.MockJobHandlerInterface
	mockJobRepository *repositories_mocks.MockJobRepositoryInterface
	mockJobMetrics    *metrics_mocks.MockJobMetricsInterface
}

func WhenProcessingJobBeforeEach(t *testing.T) *WhenProcessingJobTestingSuite {
	mockController := gomock.NewController(t)
	mockJobHandler := interfaces_mocks.NewMockJobHandlerInterface(mockController)
	mockJobHandler.EXPECT().Kind().Return(testJobKind).AnyTimes()
	mockJobRepository := repositories_mocks.NewMockJobRepositoryInterface(mockController)
	mockJobMetrics := metrics_mocks.NewMockJobMetricsInterface(mockController)

	return &WhenProcessingJobTestingSuite{
		sut: services.NewJobProcessor(services.NewJobProcessorParams{
			Logger:                zap.NewNop(),
			JobMetrics:            mockJobMetrics,
			JobProcessingSettings: newJobProcessingSettings(),
			JobRepository:         mockJobRepository,
			JobHandlers:           []interfaces.JobHandlerInterface{mockJobHandler},
		}),
		mockJobHandler:    mockJobHandler,
		mockJobRepository: mockJobRepository,
		mockJobMetrics:    mockJobMetrics,
	}
}

func (s *WhenProcessingJobTestingSuite) expectOutcome(outcome string) {
	s.mockJobMetrics.EXPECT().RecordJobFinished(gomock.Any(), testJobKind, outcome)
}

// expectFinish expects the outcome stored with state and check, on a ctx the replica's stop cannot end.
func (s *WhenProcessingJobTestingSuite) expectFinish(
	state enums.JobState,
	check func(job *models.Job) bool,
	held bool,
	err error,
) {
	s.mockJobRepository.EXPECT().
		Finish(gomock.Cond(liveCtx), gomock.Cond(func(job *models.Job) bool { return job.State == state && check(job) })).
		Return(held, err)
}

// endsWith makes the handler wait for its ctx, ended by the daemon with cause, then fail with the ctx's error.
func (s *WhenProcessingJobTestingSuite) endsWith(cancel context.CancelCauseFunc, cause error) {
	s.mockJobHandler.EXPECT().Handle(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, _ *models.Job) (string, error) {
			cancel(cause)
			<-ctx.Done()
			return "", ctx.Err()
		})
}

func TestWhenProcessingJob(t *testing.T) {
	t.Parallel()

	t.Run("Given a job an earlier attempt saved a result for", func(t *testing.T) {
		t.Parallel()

		newSavedJob := func() *models.Job {
			job := newClaimedJob("a")
			job.Result = lo.ToPtr("saved")
			return job
		}
		expectCompleted := func(suite *WhenProcessingJobTestingSuite) {
			suite.mockJobHandler.EXPECT().Handle(gomock.Any(), gomock.Any()).Times(0)
			suite.expectFinish(enums.JobStateCompleted, func(job *models.Job) bool {
				return job.Result != nil && *job.Result == "saved" && job.Error == nil
			}, true, nil)
			suite.expectOutcome(metrics_interfaces.JobOutcomeCompleted)
		}

		t.Run("Should store it completed with that result without running it", func(t *testing.T) {
			t.Parallel()

			suite := WhenProcessingJobBeforeEach(t)
			expectCompleted(suite)

			assert.NoError(t, suite.sut.ProcessJob(context.Background(), newSavedJob()))
		})

		t.Run("Should store it completed instead of requeuing it when the ctx is already stopped", func(t *testing.T) {
			t.Parallel()

			suite := WhenProcessingJobBeforeEach(t)
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			expectCompleted(suite)
			suite.mockJobRepository.EXPECT().Requeue(gomock.Any(), gomock.Any()).Times(0)

			assert.NoError(t, suite.sut.ProcessJob(ctx, newSavedJob()))
		})

		t.Run("Should store it completed instead of canceled when a cancel was requested", func(t *testing.T) {
			t.Parallel()

			suite := WhenProcessingJobBeforeEach(t)
			job := newSavedJob()
			job.CancelRequested = true
			expectCompleted(suite)

			assert.NoError(t, suite.sut.ProcessJob(context.Background(), job))
		})

		t.Run("Should store it completed instead of failed when attempts exceed the max", func(t *testing.T) {
			t.Parallel()

			suite := WhenProcessingJobBeforeEach(t)
			job := newSavedJob()
			job.Attempts = 4
			expectCompleted(suite)

			assert.NoError(t, suite.sut.ProcessJob(context.Background(), job))
		})
	})

	t.Run("Given a job claimed as the replica stopped", func(t *testing.T) {
		t.Parallel()

		t.Run("Should requeue it without running it", func(t *testing.T) {
			t.Parallel()

			suite := WhenProcessingJobBeforeEach(t)
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			suite.mockJobHandler.EXPECT().Handle(gomock.Any(), gomock.Any()).Times(0)
			suite.mockJobRepository.EXPECT().Requeue(gomock.Cond(liveCtx), gomock.Any()).Return(true, nil)
			suite.expectOutcome(metrics_interfaces.JobOutcomeRequeued)

			assert.NoError(t, suite.sut.ProcessJob(ctx, newClaimedJob("a")))
		})
	})

	t.Run("Given a job asked to cancel before it ran", func(t *testing.T) {
		t.Parallel()

		t.Run("Should store it canceled without running it", func(t *testing.T) {
			t.Parallel()

			suite := WhenProcessingJobBeforeEach(t)
			job := newClaimedJob("a")
			job.CancelRequested = true
			suite.mockJobHandler.EXPECT().Handle(gomock.Any(), gomock.Any()).Times(0)
			suite.expectFinish(enums.JobStateCanceled, anyJob, true, nil)
			suite.expectOutcome(metrics_interfaces.JobOutcomeCanceled)

			assert.NoError(t, suite.sut.ProcessJob(context.Background(), job))
		})
	})

	t.Run("Given a job claimed more often than the attempts allow", func(t *testing.T) {
		t.Parallel()

		t.Run("Should give up on it without running it", func(t *testing.T) {
			t.Parallel()

			suite := WhenProcessingJobBeforeEach(t)
			job := newClaimedJob("a")
			job.Attempts = 4
			suite.mockJobHandler.EXPECT().Handle(gomock.Any(), gomock.Any()).Times(0)
			suite.expectFinish(enums.JobStateFailed, func(job *models.Job) bool {
				return job.Error != nil && *job.Error == "gave up after 3 attempts"
			}, true, nil)
			suite.expectOutcome(metrics_interfaces.JobOutcomeAbandoned)

			assert.NoError(t, suite.sut.ProcessJob(context.Background(), job))
		})
	})

	t.Run("Given a job on its last allowed attempt", func(t *testing.T) {
		t.Parallel()

		t.Run("Should still run it", func(t *testing.T) {
			t.Parallel()

			suite := WhenProcessingJobBeforeEach(t)
			job := newClaimedJob("a")
			job.Attempts = 3
			suite.mockJobHandler.EXPECT().Handle(gomock.Any(), job).Return("done", nil)
			suite.expectFinish(enums.JobStateCompleted, func(job *models.Job) bool {
				return job.Result != nil && *job.Result == "done"
			}, true, nil)
			suite.expectOutcome(metrics_interfaces.JobOutcomeCompleted)

			assert.NoError(t, suite.sut.ProcessJob(context.Background(), job))
		})
	})

	t.Run("Given a handler that succeeds", func(t *testing.T) {
		t.Parallel()

		t.Run("Should store the job completed with its result", func(t *testing.T) {
			t.Parallel()

			suite := WhenProcessingJobBeforeEach(t)
			suite.mockJobHandler.EXPECT().Handle(gomock.Any(), gomock.Any()).Return(`{"ok":true}`, nil)
			suite.expectFinish(enums.JobStateCompleted, func(job *models.Job) bool {
				return job.Result != nil && *job.Result == `{"ok":true}` && job.Error == nil
			}, true, nil)
			suite.expectOutcome(metrics_interfaces.JobOutcomeCompleted)

			assert.NoError(t, suite.sut.ProcessJob(context.Background(), newClaimedJob("a")))
		})
	})

	t.Run("Given a handler that fails", func(t *testing.T) {
		t.Parallel()

		t.Run("Should store the job failed with the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenProcessingJobBeforeEach(t)
			suite.mockJobHandler.EXPECT().Handle(gomock.Any(), gomock.Any()).Return("", errors.New("boom"))
			suite.expectFinish(enums.JobStateFailed, func(job *models.Job) bool {
				return job.Error != nil && *job.Error == "boom"
			}, true, nil)
			suite.expectOutcome(metrics_interfaces.JobOutcomeFailed)

			assert.NoError(t, suite.sut.ProcessJob(context.Background(), newClaimedJob("a")))
		})
	})

	t.Run("Given a handler error longer than the error column", func(t *testing.T) {
		t.Parallel()

		t.Run("Should store a cut that is still valid UTF-8", func(t *testing.T) {
			t.Parallel()

			suite := WhenProcessingJobBeforeEach(t)
			// 3-byte runes: byte 1024 falls inside one.
			suite.mockJobHandler.EXPECT().Handle(gomock.Any(), gomock.Any()).
				Return("", errors.New(strings.Repeat("€", 500)))
			suite.expectFinish(enums.JobStateFailed, func(job *models.Job) bool {
				return job.Error != nil && len(*job.Error) <= 1024 && len(*job.Error) >= 1021 &&
					utf8.ValidString(*job.Error)
			}, true, nil)
			suite.expectOutcome(metrics_interfaces.JobOutcomeFailed)

			assert.NoError(t, suite.sut.ProcessJob(context.Background(), newClaimedJob("a")))
		})
	})

	t.Run("Given a handler that panics", func(t *testing.T) {
		t.Parallel()

		t.Run("Should store the job failed instead of crashing the replica", func(t *testing.T) {
			t.Parallel()

			suite := WhenProcessingJobBeforeEach(t)
			suite.mockJobHandler.EXPECT().Handle(gomock.Any(), gomock.Any()).
				DoAndReturn(func(context.Context, *models.Job) (string, error) { panic("nil map") })
			suite.expectFinish(enums.JobStateFailed, func(job *models.Job) bool {
				return job.Error != nil && *job.Error == "job handler panicked"
			}, true, nil)
			suite.expectOutcome(metrics_interfaces.JobOutcomeFailed)

			assert.NoError(t, suite.sut.ProcessJob(context.Background(), newClaimedJob("a")))
		})
	})

	t.Run("Given a job whose lease was lost while it ran", func(t *testing.T) {
		t.Parallel()

		t.Run("Should requeue it for another replica", func(t *testing.T) {
			t.Parallel()

			suite := WhenProcessingJobBeforeEach(t)
			ctx, cancel := context.WithCancelCause(context.Background())
			suite.endsWith(cancel, apperrors.ErrJobLeaseLost)
			suite.mockJobRepository.EXPECT().Requeue(gomock.Cond(liveCtx), gomock.Any()).Return(true, nil)
			suite.expectOutcome(metrics_interfaces.JobOutcomeRequeued)

			assert.NoError(t, suite.sut.ProcessJob(ctx, newClaimedJob("a")))
		})
	})

	t.Run("Given a job whose lease another replica took while it ran", func(t *testing.T) {
		t.Parallel()

		t.Run("Should count it lease lost instead of requeued", func(t *testing.T) {
			t.Parallel()

			suite := WhenProcessingJobBeforeEach(t)
			ctx, cancel := context.WithCancelCause(context.Background())
			suite.endsWith(cancel, apperrors.ErrJobLeaseLost)
			suite.mockJobRepository.EXPECT().Requeue(gomock.Any(), gomock.Any()).Return(false, nil)
			suite.expectOutcome(metrics_interfaces.JobOutcomeLeaseLost)

			assert.NoError(t, suite.sut.ProcessJob(ctx, newClaimedJob("a")))
		})
	})

	t.Run("Given a job asked to cancel while it ran", func(t *testing.T) {
		t.Parallel()

		t.Run("Should store it canceled", func(t *testing.T) {
			t.Parallel()

			suite := WhenProcessingJobBeforeEach(t)
			ctx, cancel := context.WithCancelCause(context.Background())
			suite.endsWith(cancel, apperrors.ErrJobCancelRequested)
			suite.expectFinish(enums.JobStateCanceled, anyJob, true, nil)
			suite.expectOutcome(metrics_interfaces.JobOutcomeCanceled)

			assert.NoError(t, suite.sut.ProcessJob(ctx, newClaimedJob("a")))
		})
	})

	t.Run("Given a job whose replica stopped while it ran", func(t *testing.T) {
		t.Parallel()

		t.Run("Should requeue it for another replica", func(t *testing.T) {
			t.Parallel()

			suite := WhenProcessingJobBeforeEach(t)
			ctx, cancel := context.WithCancelCause(context.Background())
			suite.endsWith(cancel, nil)
			suite.mockJobRepository.EXPECT().Requeue(gomock.Cond(liveCtx), gomock.Any()).Return(true, nil)
			suite.expectOutcome(metrics_interfaces.JobOutcomeRequeued)

			assert.NoError(t, suite.sut.ProcessJob(ctx, newClaimedJob("a")))
		})
	})

	t.Run("Given a handler that succeeds after its ctx ended", func(t *testing.T) {
		t.Parallel()

		t.Run("Should store it completed with its result", func(t *testing.T) {
			t.Parallel()

			suite := WhenProcessingJobBeforeEach(t)
			ctx, cancel := context.WithCancelCause(context.Background())
			suite.mockJobHandler.EXPECT().Handle(gomock.Any(), gomock.Any()).
				DoAndReturn(func(context.Context, *models.Job) (string, error) {
					cancel(apperrors.ErrJobCancelRequested)
					return "done anyway", nil
				})
			suite.expectFinish(enums.JobStateCompleted, func(job *models.Job) bool {
				return job.Result != nil && *job.Result == "done anyway"
			}, true, nil)
			suite.expectOutcome(metrics_interfaces.JobOutcomeCompleted)

			assert.NoError(t, suite.sut.ProcessJob(ctx, newClaimedJob("a")))
		})
	})

	t.Run("Given an outcome stored after the lease was lost", func(t *testing.T) {
		t.Parallel()

		t.Run("Should count the job lease lost instead of completed", func(t *testing.T) {
			t.Parallel()

			suite := WhenProcessingJobBeforeEach(t)
			suite.mockJobHandler.EXPECT().Handle(gomock.Any(), gomock.Any()).Return("", nil)
			suite.expectFinish(enums.JobStateCompleted, anyJob, false, nil)
			suite.expectOutcome(metrics_interfaces.JobOutcomeLeaseLost)

			assert.NoError(t, suite.sut.ProcessJob(context.Background(), newClaimedJob("a")))
		})
	})

	t.Run("Given an outcome the database refuses", func(t *testing.T) {
		t.Parallel()

		t.Run("Should count it not recorded and report the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenProcessingJobBeforeEach(t)
			suite.mockJobHandler.EXPECT().Handle(gomock.Any(), gomock.Any()).Return("", nil)
			suite.expectFinish(enums.JobStateCompleted, anyJob, false, errors.New("database down"))
			suite.expectOutcome(metrics_interfaces.JobOutcomeNotRecorded)

			assert.ErrorContains(t, suite.sut.ProcessJob(context.Background(), newClaimedJob("a")), "database down")
		})
	})

	t.Run("Given a requeue the database refuses", func(t *testing.T) {
		t.Parallel()

		t.Run("Should count it not recorded and report the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenProcessingJobBeforeEach(t)
			ctx, cancel := context.WithCancelCause(context.Background())
			suite.endsWith(cancel, nil)
			suite.mockJobRepository.EXPECT().
				Requeue(gomock.Any(), gomock.Any()).
				Return(false, errors.New("database down"))
			suite.expectOutcome(metrics_interfaces.JobOutcomeNotRecorded)

			assert.ErrorContains(t, suite.sut.ProcessJob(ctx, newClaimedJob("a")), "database down")
		})
	})
}
