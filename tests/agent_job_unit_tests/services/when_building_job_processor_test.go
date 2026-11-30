package services_test

import (
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/models/enums"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/services"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/services/interfaces"
	metrics_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_job_mocks/metrics_mocks/interfaces_mocks"
	repositories_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_job_mocks/repositories_mocks"
	interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_job_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

func TestWhenBuildingJobProcessor(t *testing.T) {
	t.Parallel()

	t.Run("Given handlers for two kinds", func(t *testing.T) {
		t.Parallel()

		t.Run("Should report both kinds", func(t *testing.T) {
			t.Parallel()

			mockController := gomock.NewController(t)
			first := interfaces_mocks.NewMockJobHandlerInterface(mockController)
			first.EXPECT().Kind().Return(enums.JobKind("a")).AnyTimes()
			second := interfaces_mocks.NewMockJobHandlerInterface(mockController)
			second.EXPECT().Kind().Return(enums.JobKind("b")).AnyTimes()

			sut := services.NewJobProcessor(services.NewJobProcessorParams{
				Logger:                zap.NewNop(),
				JobMetrics:            metrics_mocks.NewMockJobMetricsInterface(mockController),
				JobProcessingSettings: newJobProcessingSettings(),
				JobRepository:         repositories_mocks.NewMockJobRepositoryInterface(mockController),
				JobHandlers:           []interfaces.JobHandlerInterface{first, second},
			})

			assert.ElementsMatch(t, []enums.JobKind{"a", "b"}, sut.Kinds())
		})
	})

	t.Run("Given two handlers for one kind", func(t *testing.T) {
		t.Parallel()

		t.Run("Should panic rather than pick one of them", func(t *testing.T) {
			t.Parallel()

			mockController := gomock.NewController(t)
			first := interfaces_mocks.NewMockJobHandlerInterface(mockController)
			first.EXPECT().Kind().Return(testJobKind).AnyTimes()
			second := interfaces_mocks.NewMockJobHandlerInterface(mockController)
			second.EXPECT().Kind().Return(testJobKind).AnyTimes()

			assert.Panics(t, func() {
				services.NewJobProcessor(services.NewJobProcessorParams{
					Logger:                zap.NewNop(),
					JobMetrics:            metrics_mocks.NewMockJobMetricsInterface(mockController),
					JobProcessingSettings: newJobProcessingSettings(),
					JobRepository:         repositories_mocks.NewMockJobRepositoryInterface(mockController),
					JobHandlers:           []interfaces.JobHandlerInterface{first, second},
				})
			})
		})
	})
}
