package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/services"
	interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_job_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

type WhenTickingFinishedJobPurgeDaemonTestingSuite struct {
	sut *services.FinishedJobPurgeDaemon

	mockFinishedJobPurger *interfaces_mocks.MockFinishedJobPurgerInterface
	logs                  *observer.ObservedLogs
}

func WhenTickingFinishedJobPurgeDaemonBeforeEach(t *testing.T) *WhenTickingFinishedJobPurgeDaemonTestingSuite {
	mockController := gomock.NewController(t)
	mockFinishedJobPurger := interfaces_mocks.NewMockFinishedJobPurgerInterface(mockController)
	core, logs := observer.New(zapcore.DebugLevel)

	return &WhenTickingFinishedJobPurgeDaemonTestingSuite{
		sut: services.NewFinishedJobPurgeDaemon(
			zap.New(core),
			mockFinishedJobPurger,
			newJobProcessingSettings(),
		),
		mockFinishedJobPurger: mockFinishedJobPurger,
		logs:                  logs,
	}
}

func TestWhenTickingFinishedJobPurgeDaemon(t *testing.T) {
	t.Parallel()

	t.Run("Given the purge succeeds", func(t *testing.T) {
		t.Parallel()

		t.Run("Should log nothing", func(t *testing.T) {
			t.Parallel()

			suite := WhenTickingFinishedJobPurgeDaemonBeforeEach(t)
			suite.mockFinishedJobPurger.EXPECT().PurgeFinishedJobs(gomock.Any()).Return(nil)

			suite.sut.Tick(context.Background())

			assert.Zero(t, suite.logs.Len())
		})
	})

	t.Run("Given the purge fails", func(t *testing.T) {
		t.Parallel()

		t.Run("Should log the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenTickingFinishedJobPurgeDaemonBeforeEach(t)
			suite.mockFinishedJobPurger.EXPECT().PurgeFinishedJobs(gomock.Any()).
				Return(errors.New("database down"))

			suite.sut.Tick(context.Background())

			assert.Equal(t, 1, suite.logs.FilterLevelExact(zapcore.ErrorLevel).Len())
		})
	})

	t.Run("Given a canceled context", func(t *testing.T) {
		t.Parallel()

		t.Run("Should not purge", func(t *testing.T) {
			t.Parallel()

			suite := WhenTickingFinishedJobPurgeDaemonBeforeEach(t)
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			suite.mockFinishedJobPurger.EXPECT().PurgeFinishedJobs(gomock.Any()).Times(0)

			suite.sut.Tick(ctx)
		})
	})
}
