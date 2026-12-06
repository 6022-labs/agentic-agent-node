package responses_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/responses"
	"github.com/6022-labs/agentic-agent-node/src/common/a2a"
	"github.com/stretchr/testify/assert"
)

func storedTask(state interfaces.A2ATaskState) *interfaces.A2ATask {
	return &interfaces.A2ATask{
		Id:             "task-1",
		State:          state,
		ConversationId: "ctx-1",
		UpdatedAt:      time.Date(2026, 12, 5, 10, 30, 0, 0, time.UTC),
	}
}

func mappedTask(t *testing.T, stored *interfaces.A2ATask) *a2a.Task {
	t.Helper()
	var response responses.HandleA2AMessageResponse
	response.FromTask(a2aSendMessageRequest(""), stored)
	task, ok := response.Response.Result.(*a2a.Task)
	if !assert.True(t, ok) {
		return &a2a.Task{}
	}
	return task
}

func TestWhenMappingATaskToAnA2AResponse(t *testing.T) {
	t.Parallel()

	t.Run("Given a task in each state", func(t *testing.T) {
		t.Parallel()

		states := map[interfaces.A2ATaskState]string{
			interfaces.A2ATaskStateSubmitted: a2a.TaskStateSubmitted,
			interfaces.A2ATaskStateWorking:   a2a.TaskStateWorking,
			interfaces.A2ATaskStateCompleted: a2a.TaskStateCompleted,
			interfaces.A2ATaskStateFailed:    a2a.TaskStateFailed,
			interfaces.A2ATaskStateCanceled:  a2a.TaskStateCanceled,
		}

		t.Run("Should report the matching A2A task state", func(t *testing.T) {
			t.Parallel()

			for state, expected := range states {
				assert.Equal(t, expected, mappedTask(t, storedTask(state)).Status.State, string(state))
			}
		})
	})

	t.Run("Given a working task", func(t *testing.T) {
		t.Parallel()

		t.Run("Should carry its id, contextId and last update, with no artifact or status message", func(t *testing.T) {
			t.Parallel()

			task := mappedTask(t, storedTask(interfaces.A2ATaskStateWorking))

			assert.Equal(t, "task-1", task.Id)
			assert.Equal(t, "ctx-1", task.ContextId)
			assert.Equal(t, "2026-12-05T10:30:00Z", task.Status.Timestamp)
			assert.Empty(t, task.Artifacts)
			assert.Nil(t, task.Status.Message)
		})
	})

	t.Run("Given a response in a state A2A tasks do not have", func(t *testing.T) {
		t.Parallel()

		t.Run("Should report TASK_STATE_UNSPECIFIED", func(t *testing.T) {
			t.Parallel()

			task := mappedTask(t, storedTask(interfaces.A2ATaskState("paused")))

			assert.Equal(t, a2a.TaskStateUnspecified, task.Status.State)
		})
	})

	t.Run("Given a completed unpaid task", func(t *testing.T) {
		t.Parallel()

		stored := storedTask(interfaces.A2ATaskStateCompleted)
		stored.Result = &interfaces.A2ATaskResult{Completed: true, Reply: "the answer"}

		t.Run("Should put the answer in an artifact named after the task, with no status message", func(t *testing.T) {
			t.Parallel()

			task := mappedTask(t, stored)

			assert.Equal(
				t,
				[]a2a.Artifact{{ArtifactId: "task-1", Parts: []a2a.Part{{Text: "the answer"}}}},
				task.Artifacts,
			)
			assert.Nil(t, task.Status.Message)
		})
	})

	t.Run("Given a completed task without a result", func(t *testing.T) {
		t.Parallel()

		stored := storedTask(interfaces.A2ATaskStateCompleted)

		t.Run("Should report it completed without an artifact", func(t *testing.T) {
			t.Parallel()

			task := mappedTask(t, stored)

			assert.Equal(t, a2a.TaskStateCompleted, task.Status.State)
			assert.Empty(t, task.Artifacts)
		})
	})

	t.Run("Given a completed paid task", func(t *testing.T) {
		t.Parallel()

		receipt := json.RawMessage(`{"success":true,"transaction":"0xtxhash"}`)
		stored := storedTask(interfaces.A2ATaskStateCompleted)
		stored.Result = &interfaces.A2ATaskResult{Completed: true, Reply: "the answer", PaymentReceipt: receipt}

		t.Run(
			"Should report the a2a-x402 payment status and receipts in the agent's status message",
			func(t *testing.T) {
				t.Parallel()

				task := mappedTask(t, stored)

				if assert.NotNil(t, task.Status.Message) {
					assert.Equal(t, a2a.RoleAgent, task.Status.Message.Role)
					assert.Equal(t, "task-1", task.Status.Message.TaskId)
					assert.Equal(t, "ctx-1", task.Status.Message.ContextId)
					assert.Equal(
						t,
						a2a.X402PaymentStatusCompleted,
						task.Status.Message.Metadata[a2a.X402PaymentStatusKey],
					)
					assert.Equal(
						t,
						[]json.RawMessage{receipt},
						task.Status.Message.Metadata[a2a.X402PaymentReceiptsKey],
					)
				}
			},
		)
	})

	t.Run("Given a failed task", func(t *testing.T) {
		t.Parallel()

		stored := storedTask(interfaces.A2ATaskStateFailed)
		stored.Error = new(string)
		*stored.Error = "the payment could not be settled"

		t.Run("Should explain the failure in the agent's status message, with no artifact", func(t *testing.T) {
			t.Parallel()

			task := mappedTask(t, stored)

			if assert.NotNil(t, task.Status.Message) {
				assert.Equal(t, []a2a.Part{{Text: "the payment could not be settled"}}, task.Status.Message.Parts)
				assert.Nil(t, task.Status.Message.Metadata)
			}
			assert.Empty(t, task.Artifacts)
		})
	})

	t.Run("Given a task without a conversation", func(t *testing.T) {
		t.Parallel()

		stored := storedTask(interfaces.A2ATaskStateSubmitted)
		stored.ConversationId = ""

		t.Run("Should leave its contextId empty", func(t *testing.T) {
			t.Parallel()

			assert.Empty(t, mappedTask(t, stored).ContextId)
		})
	})
}

func TestWhenMappingASubmittedTaskToAnA2AResponse(t *testing.T) {
	t.Parallel()

	t.Run("Given a task the call stored", func(t *testing.T) {
		t.Parallel()

		t.Run("Should answer it as a SendMessage task result, served", func(t *testing.T) {
			t.Parallel()

			var response responses.HandleA2AMessageResponse
			response.FromSubmittedTask(a2aSendMessageRequest(""), storedTask(interfaces.A2ATaskStateSubmitted), true)

			assert.True(t, response.TurnServed)
			assert.Empty(t, response.PaymentReceipt)
			if result, ok := response.Response.Result.(*a2a.SendMessageResult); assert.True(t, ok) {
				assert.Nil(t, result.Message)
				if assert.NotNil(t, result.Task) {
					assert.Equal(t, "task-1", result.Task.Id)
				}
			}
		})
	})

	t.Run("Given a task an earlier call already stored", func(t *testing.T) {
		t.Parallel()

		t.Run("Should answer it without serving a turn", func(t *testing.T) {
			t.Parallel()

			var response responses.HandleA2AMessageResponse
			response.FromSubmittedTask(a2aSendMessageRequest(""), storedTask(interfaces.A2ATaskStateWorking), false)

			assert.False(t, response.TurnServed)
		})
	})
}

func TestWhenMappingATaskPageToAnA2AResponse(t *testing.T) {
	t.Parallel()

	tasks := []interfaces.A2ATask{
		*storedTask(interfaces.A2ATaskStateWorking),
		*storedTask(interfaces.A2ATaskStateCompleted),
	}

	t.Run("Given a page with tasks left after it", func(t *testing.T) {
		t.Parallel()

		filter := &interfaces.A2ATaskFilter{Offset: 2, Limit: 2}

		t.Run("Should hand out the next page number as nextPageToken with the page size and total", func(t *testing.T) {
			t.Parallel()

			var response responses.HandleA2AMessageResponse
			response.FromTaskPage(a2aSendMessageRequest(""), filter, tasks, 5)

			result, ok := response.Response.Result.(*a2a.ListTasksResult)
			if assert.True(t, ok) {
				assert.Len(t, result.Tasks, 2)
				assert.Equal(t, "3", result.NextPageToken)
				assert.Equal(t, 2, result.PageSize)
				assert.Equal(t, 5, result.TotalSize)
			}
			assert.False(t, response.TurnServed)
		})
	})

	t.Run("Given the last page", func(t *testing.T) {
		t.Parallel()

		filter := &interfaces.A2ATaskFilter{Offset: 2, Limit: 2}

		t.Run("Should hand out no nextPageToken", func(t *testing.T) {
			t.Parallel()

			var response responses.HandleA2AMessageResponse
			response.FromTaskPage(a2aSendMessageRequest(""), filter, tasks, 4)

			result, ok := response.Response.Result.(*a2a.ListTasksResult)
			if assert.True(t, ok) {
				assert.Empty(t, result.NextPageToken)
			}
		})
	})

	t.Run("Given no tasks", func(t *testing.T) {
		t.Parallel()

		filter := &interfaces.A2ATaskFilter{Limit: 50}

		t.Run("Should answer an empty task list, not null", func(t *testing.T) {
			t.Parallel()

			var response responses.HandleA2AMessageResponse
			response.FromTaskPage(a2aSendMessageRequest(""), filter, nil, 0)

			encoded, err := json.Marshal(response.Response.Result)
			assert.NoError(t, err)
			assert.Contains(t, string(encoded), `"tasks":[]`)
		})
	})

	t.Run("Given completed tasks and no includeArtifacts", func(t *testing.T) {
		t.Parallel()

		t.Run("Should leave the artifacts out of every task", func(t *testing.T) {
			t.Parallel()

			var response responses.HandleA2AMessageResponse
			response.FromTaskPage(
				a2aSendMessageRequest(""),
				&interfaces.A2ATaskFilter{Limit: 50},
				completedTasks(),
				1,
			)

			result, ok := response.Response.Result.(*a2a.ListTasksResult)
			if assert.True(t, ok) && assert.Len(t, result.Tasks, 1) {
				assert.Nil(t, result.Tasks[0].Artifacts)
			}
		})
	})

	t.Run("Given completed tasks and includeArtifacts", func(t *testing.T) {
		t.Parallel()

		t.Run("Should keep each task's artifacts", func(t *testing.T) {
			t.Parallel()

			request := a2aSendMessageRequest("")
			request.Params.IncludeArtifacts = true
			var response responses.HandleA2AMessageResponse
			response.FromTaskPage(request, &interfaces.A2ATaskFilter{Limit: 50}, completedTasks(), 1)

			result, ok := response.Response.Result.(*a2a.ListTasksResult)
			if assert.True(t, ok) && assert.Len(t, result.Tasks, 1) {
				assert.Equal(
					t,
					[]a2a.Artifact{{ArtifactId: "task-1", Parts: []a2a.Part{{Text: "the answer"}}}},
					result.Tasks[0].Artifacts,
				)
			}
		})
	})
}

// completedTasks is one completed task whose result holds an answer.
func completedTasks() []interfaces.A2ATask {
	stored := storedTask(interfaces.A2ATaskStateCompleted)
	stored.Result = &interfaces.A2ATaskResult{Completed: true, Reply: "the answer"}
	return []interfaces.A2ATask{*stored}
}
