package services_test

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/services"
	interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_job_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

type WhenStoppingFinishedJobPurgeDaemonTestingSuite struct {
	sut *services.FinishedJobPurgeDaemon

	mockFinishedJobPurger *interfaces_mocks.MockFinishedJobPurgerInterface
}

func WhenStoppingFinishedJobPurgeDaemonBeforeEach(t *testing.T) *WhenStoppingFinishedJobPurgeDaemonTestingSuite {
	mockFinishedJobPurger := interfaces_mocks.NewMockFinishedJobPurgerInterface(gomock.NewController(t))

	return &WhenStoppingFinishedJobPurgeDaemonTestingSuite{
		sut: services.NewFinishedJobPurgeDaemon(
			zap.NewNop(),
			mockFinishedJobPurger,
			newJobProcessingSettings(),
		),
		mockFinishedJobPurger: mockFinishedJobPurger,
	}
}

func TestWhenStoppingFinishedJobPurgeDaemon(t *testing.T) {
	t.Parallel()

	t.Run("Given a daemon never started", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return at once", func(t *testing.T) {
			t.Parallel()

			suite := WhenStoppingFinishedJobPurgeDaemonBeforeEach(t)
			stopped := make(chan struct{})

			go func() {
				suite.sut.Stop()
				close(stopped)
			}()

			select {
			case <-stopped:
			case <-time.After(time.Second):
				t.Error("Stop blocked on a daemon never started")
			}
		})
	})

	t.Run("Given a purge in flight", func(t *testing.T) {
		t.Parallel()

		t.Run("Should wait for it", func(t *testing.T) {
			t.Parallel()

			suite := WhenStoppingFinishedJobPurgeDaemonBeforeEach(t)
			purging := make(chan struct{})
			purged := atomic.Bool{}
			suite.mockFinishedJobPurger.EXPECT().PurgeFinishedJobs(gomock.Any()).
				DoAndReturn(func(context.Context) error {
					close(purging)
					time.Sleep(20 * time.Millisecond)
					purged.Store(true)
					return nil
				})

			suite.sut.Start(context.Background())
			<-purging
			suite.sut.Stop()

			assert.True(t, purged.Load())
		})
	})
}
