package services_test

import (
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/services"
	"github.com/stretchr/testify/assert"
)

type WhenAnnouncingJobTestingSuite struct {
	sut *services.JobAnnouncer
}

func WhenAnnouncingJobBeforeEach() *WhenAnnouncingJobTestingSuite {
	return &WhenAnnouncingJobTestingSuite{sut: services.NewJobAnnouncer()}
}

func TestWhenAnnouncingJob(t *testing.T) {
	t.Parallel()

	t.Run("Given no announced job", func(t *testing.T) {
		t.Parallel()

		t.Run("Should not signal the daemon", func(t *testing.T) {
			t.Parallel()

			suite := WhenAnnouncingJobBeforeEach()

			assert.Empty(t, suite.sut.Announced())
		})
	})

	t.Run("Given several jobs announced before the daemon reads the signal", func(t *testing.T) {
		t.Parallel()

		t.Run("Should signal it only once", func(t *testing.T) {
			t.Parallel()

			suite := WhenAnnouncingJobBeforeEach()

			suite.sut.Announce()
			suite.sut.Announce()

			assert.Len(t, suite.sut.Announced(), 1)
		})
	})
}
