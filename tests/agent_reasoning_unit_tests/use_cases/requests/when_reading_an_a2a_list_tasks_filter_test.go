package requests_test

import (
	"math"
	"strconv"
	"testing"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/common/a2a"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func a2aCallRequest(method a2a.Method, configure func(params *a2a.Params)) *requests.HandleA2AMessageRequest {
	req := validA2ARequest()
	req.Method = method
	configure(&req.Params)
	return req
}

func listTasksRequest(configure func(params *a2a.Params)) *requests.HandleA2AMessageRequest {
	return a2aCallRequest(a2a.MethodListTasks, configure)
}

func TestWhenReadingAnA2AListTasksFilter(t *testing.T) {
	t.Parallel()

	t.Run("Given no paging, contextId or status", func(t *testing.T) {
		t.Parallel()

		t.Run("Should read the first page of 50 tasks of any context and state", func(t *testing.T) {
			t.Parallel()

			filter, err := listTasksRequest(func(*a2a.Params) {}).ToA2ATaskFilter("0xcaller")

			assert.NoError(t, err)
			assert.Equal(t, &interfaces.A2ATaskFilter{OwnerId: "0xcaller", Offset: 0, Limit: 50}, filter)
		})
	})

	t.Run("Given a pageSize over 100", func(t *testing.T) {
		t.Parallel()

		t.Run("Should cap the page at 100 tasks", func(t *testing.T) {
			t.Parallel()

			filter, err := listTasksRequest(
				func(p *a2a.Params) { p.PageSize = lo.ToPtr(500) },
			).ToA2ATaskFilter("0xcaller")

			assert.NoError(t, err)
			assert.Equal(t, 100, filter.Limit)
		})
	})

	t.Run("Given pageToken 3 with a pageSize of 20", func(t *testing.T) {
		t.Parallel()

		t.Run("Should start the page after the first 40 tasks", func(t *testing.T) {
			t.Parallel()

			filter, err := listTasksRequest(func(p *a2a.Params) {
				p.PageSize = lo.ToPtr(20)
				p.PageToken = " 3 "
			}).ToA2ATaskFilter("0xcaller")

			assert.NoError(t, err)
			assert.Equal(t, 40, filter.Offset)
			assert.Equal(t, 20, filter.Limit)
		})
	})

	t.Run("Given a pageToken that is not a page number", func(t *testing.T) {
		t.Parallel()

		t.Run("Should reject on the params.pageToken field", func(t *testing.T) {
			t.Parallel()

			_, err := listTasksRequest(func(p *a2a.Params) { p.PageToken = "abc" }).ToA2ATaskFilter("0xcaller")

			assertValidationField(t, err, "params.pageToken")
		})
	})

	t.Run("Given pageToken 0", func(t *testing.T) {
		t.Parallel()

		t.Run("Should reject on the params.pageToken field", func(t *testing.T) {
			t.Parallel()

			_, err := listTasksRequest(func(p *a2a.Params) { p.PageToken = "0" }).ToA2ATaskFilter("0xcaller")

			assertValidationField(t, err, "params.pageToken")
		})
	})

	t.Run("Given a pageToken whose offset would overflow", func(t *testing.T) {
		t.Parallel()

		t.Run("Should reject on the params.pageToken field", func(t *testing.T) {
			t.Parallel()

			_, err := listTasksRequest(func(p *a2a.Params) {
				p.PageToken = strconv.Itoa(math.MaxInt32/50 + 1)
			}).ToA2ATaskFilter("0xcaller")

			assertValidationField(t, err, "params.pageToken")
		})
	})

	t.Run("Given the largest pageToken whose offset fits", func(t *testing.T) {
		t.Parallel()

		t.Run("Should accept it with a non-negative offset", func(t *testing.T) {
			t.Parallel()

			filter, err := listTasksRequest(func(p *a2a.Params) {
				p.PageToken = strconv.Itoa(math.MaxInt32 / 50)
			}).ToA2ATaskFilter("0xcaller")

			assert.NoError(t, err)
			assert.GreaterOrEqual(t, filter.Offset, 0)
		})
	})

	t.Run("Given a padded contextId", func(t *testing.T) {
		t.Parallel()

		t.Run("Should narrow the tasks to the trimmed contextId", func(t *testing.T) {
			t.Parallel()

			filter, err := listTasksRequest(func(p *a2a.Params) { p.ContextId = " ctx-1 " }).ToA2ATaskFilter("0xcaller")

			assert.NoError(t, err)
			assert.Equal(t, lo.ToPtr("ctx-1"), filter.ConversationId)
		})
	})

	t.Run("Given the status TASK_STATE_COMPLETED", func(t *testing.T) {
		t.Parallel()

		t.Run("Should narrow the tasks to the completed state", func(t *testing.T) {
			t.Parallel()

			filter, err := listTasksRequest(
				func(p *a2a.Params) { p.Status = a2a.TaskStateCompleted },
			).ToA2ATaskFilter("0xcaller")

			assert.NoError(t, err)
			assert.Equal(t, lo.ToPtr(interfaces.A2ATaskStateCompleted), filter.State)
		})
	})

	t.Run("Given the status TASK_STATE_UNSPECIFIED", func(t *testing.T) {
		t.Parallel()

		t.Run("Should match tasks in any state", func(t *testing.T) {
			t.Parallel()

			filter, err := listTasksRequest(
				func(p *a2a.Params) { p.Status = "TASK_STATE_UNSPECIFIED" },
			).ToA2ATaskFilter("0xcaller")

			assert.NoError(t, err)
			assert.Nil(t, filter.State)
		})
	})

	t.Run("Given a status without the TASK_STATE_ prefix", func(t *testing.T) {
		t.Parallel()

		t.Run("Should reject on the params.status field", func(t *testing.T) {
			t.Parallel()

			_, err := listTasksRequest(func(p *a2a.Params) { p.Status = "completed" }).ToA2ATaskFilter("0xcaller")

			assertValidationField(t, err, "params.status")
		})
	})

	t.Run("Given an A2A status this agent's tasks never take", func(t *testing.T) {
		t.Parallel()

		for _, status := range []string{
			a2a.TaskStateInputRequired,
			a2a.TaskStateRejected,
			a2a.TaskStateAuthRequired,
		} {
			t.Run("Should accept "+status+" as a state no A2A task takes", func(t *testing.T) {
				t.Parallel()

				filter, err := listTasksRequest(func(p *a2a.Params) { p.Status = status }).ToA2ATaskFilter("0xcaller")

				assert.NoError(t, err)
				if assert.NotNil(t, filter.State) {
					assert.NotContains(t, []interfaces.A2ATaskState{
						interfaces.A2ATaskStateSubmitted,
						interfaces.A2ATaskStateWorking,
						interfaces.A2ATaskStateCompleted,
						interfaces.A2ATaskStateFailed,
						interfaces.A2ATaskStateCanceled,
					}, *filter.State)
				}
			})
		}
	})

	t.Run("Given a TASK_STATE_ status A2A does not define", func(t *testing.T) {
		t.Parallel()

		t.Run("Should reject on the params.status field", func(t *testing.T) {
			t.Parallel()

			_, err := listTasksRequest(func(p *a2a.Params) { p.Status = "TASK_STATE_FOO" }).ToA2ATaskFilter("0xcaller")

			assertValidationField(t, err, "params.status")
		})
	})

	t.Run("Given an RFC 3339 statusTimestampAfter", func(t *testing.T) {
		t.Parallel()

		t.Run("Should narrow the tasks to those updated at or after it", func(t *testing.T) {
			t.Parallel()

			filter, err := listTasksRequest(func(p *a2a.Params) {
				p.StatusTimestampAfter = " 2023-10-27T10:00:00Z "
			}).ToA2ATaskFilter("0xcaller")

			assert.NoError(t, err)
			if assert.NotNil(t, filter.UpdatedAfter) {
				assert.True(t, filter.UpdatedAfter.Equal(time.Date(2023, 10, 27, 10, 0, 0, 0, time.UTC)))
			}
		})
	})

	t.Run("Given a statusTimestampAfter that is not an ISO 8601 timestamp", func(t *testing.T) {
		t.Parallel()

		t.Run("Should reject on the params.statusTimestampAfter field", func(t *testing.T) {
			t.Parallel()

			_, err := listTasksRequest(
				func(p *a2a.Params) { p.StatusTimestampAfter = "yesterday" },
			).ToA2ATaskFilter("0xcaller")

			assertValidationField(t, err, "params.statusTimestampAfter")
		})
	})
}

func TestWhenValidatingAnA2ATaskId(t *testing.T) {
	t.Parallel()

	t.Run("Given a blank params.id", func(t *testing.T) {
		t.Parallel()

		t.Run("Should reject on the params.id field", func(t *testing.T) {
			t.Parallel()

			req := a2aCallRequest(a2a.MethodGetTask, func(p *a2a.Params) { p.Id = "  " })

			assertValidationField(t, req.ValidateTaskId(), "params.id")
		})
	})

	t.Run("Given a padded params.id", func(t *testing.T) {
		t.Parallel()

		t.Run("Should trim the task id", func(t *testing.T) {
			t.Parallel()

			req := a2aCallRequest(a2a.MethodGetTask, func(p *a2a.Params) { p.Id = " task-1 " })

			assert.NoError(t, req.ValidateTaskId())
			assert.Equal(t, "task-1", req.Params.Id)
		})
	})
}
