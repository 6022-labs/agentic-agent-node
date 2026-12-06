package services_test

import (
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_job_reasoning/services"
	use_cases_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_reasoning_mocks/use_cases_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

type WhenGettingA2ATaskJobKindTestingSuite struct {
	sut *services.A2ATaskJobHandler
}

func WhenGettingA2ATaskJobKindBeforeEach(t *testing.T) *WhenGettingA2ATaskJobKindTestingSuite {
	mockController := gomock.NewController(t)

	return &WhenGettingA2ATaskJobKindTestingSuite{
		sut: services.NewA2ATaskJobHandler(
			zap.NewNop(),
			use_cases_mocks.NewMockHandleA2ATaskInterface(mockController),
		),
	}
}

func TestWhenGettingA2ATaskJobKind(t *testing.T) {
	t.Parallel()

	t.Run("Given an A2A task job handler", func(t *testing.T) {
		t.Parallel()

		t.Run("Should claim the a2a_task kind", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingA2ATaskJobKindBeforeEach(t)

			assert.Equal(t, enums.JobKindA2ATask, suite.sut.Kind())
		})
	})
}
