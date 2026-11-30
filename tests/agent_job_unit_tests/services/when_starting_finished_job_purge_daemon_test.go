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

type WhenStartingFinishedJobPurgeDaemonTestingSuite struct {
	mockFinishedJobPurger *interfaces_mocks.MockFinishedJobPurgerInterface
}

func WhenStartingFinishedJobPurgeDaemonBeforeEach(t *testing.T) *WhenStartingFinishedJobPurgeDaemonTestingSuite {
	return &WhenStartingFinishedJobPurgeDaemonTestingSuite{
		mockFinishedJobPurger: interfaces_mocks.NewMockFinishedJobPurgerInterface(gomock.NewController(t)),
	}
}

func (s *WhenStartingFinishedJobPurgeDaemonTestingSuite) newSut(
	purgeInterval time.Duration,
) *services.FinishedJobPurgeDaemon {
	jobProcessingSettings := newJobProcessingSettings()
	jobProcessingSettings.PurgeInterval = purgeInterval
	return services.NewFinishedJobPurgeDaemon(zap.NewNop(), s.mockFinishedJobPurger, jobProcessingSettings)
}

// countsPurges makes every purge succeed and counts them.
func (s *WhenStartingFinishedJobPurgeDaemonTestingSuite) countsPurges() *atomic.Int32 {
	purges := &atomic.Int32{}
	s.mockFinishedJobPurger.EXPECT().PurgeFinishedJobs(gomock.Any()).
		DoAndReturn(func(context.Context) error {
			purges.Add(1)
			return nil
		}).AnyTimes()
	return purges
}

func TestWhenStartingFinishedJobPurgeDaemon(t *testing.T) {
	t.Parallel()

	t.Run("Given a daemon started twice", func(t *testing.T) {
		t.Parallel()

		t.Run("Should purge once at once and run a single loop", func(t *testing.T) {
			t.Parallel()

			suite := WhenStartingFinishedJobPurgeDaemonBeforeEach(t)
			purges := suite.countsPurges()
			sut := suite.newSut(time.Hour)

			sut.Start(context.Background())
			sut.Start(context.Background())
			defer sut.Stop()

			assert.Eventually(t, func() bool { return purges.Load() == 1 }, time.Second, time.Millisecond)
			assert.Never(t, func() bool { return purges.Load() > 1 }, 50*time.Millisecond, time.Millisecond)
		})
	})

	t.Run("Given a short interval", func(t *testing.T) {
		t.Parallel()

		t.Run("Should keep purging on every tick", func(t *testing.T) {
			t.Parallel()

			suite := WhenStartingFinishedJobPurgeDaemonBeforeEach(t)
			purges := suite.countsPurges()
			sut := suite.newSut(5 * time.Millisecond)

			sut.Start(context.Background())
			defer sut.Stop()

			assert.Eventually(t, func() bool { return purges.Load() >= 3 }, time.Second, time.Millisecond)
		})
	})
}
