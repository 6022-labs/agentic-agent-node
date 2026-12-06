package repositories_test

import (
	"context"
	"strings"
	"testing"
	"time"

	job_repositories "github.com/6022-labs/agentic-agent-node/src/agent_job/repositories"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/runtime_db"
	"github.com/6022-labs/agentic-agent-node/src/runtime_db/repositories"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/container_builders"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/model_builders"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

type WhenCountingJobsByOwnerTestingSuite struct {
	dbName                   string
	dbClient                 *runtime_db.DatabaseClient
	databaseContainerBuilder container_builders.DatabaseContainerBuilderInterface
	sut                      *repositories.JobRepository
}

func WhenCountingJobsByOwnerBeforeEach(tc *common_tests.DatabaseTestCase) *WhenCountingJobsByOwnerTestingSuite {
	databaseContainerBuilder, dbName, dbClient := newMigratedDatabase(tc)

	return &WhenCountingJobsByOwnerTestingSuite{
		dbName:                   dbName,
		dbClient:                 dbClient,
		databaseContainerBuilder: databaseContainerBuilder,
		sut:                      repositories.NewJobRepository(dbClient),
	}
}

func WhenCountingJobsByOwnerAfterEach(suite *WhenCountingJobsByOwnerTestingSuite) {
	_ = suite.dbClient.Close()
	suite.databaseContainerBuilder.DropDatabase(suite.dbName)
}

func TestWhenCountingJobsByOwner(t *testing.T) {
	t.Parallel()

	for _, tc := range common_tests.DatabaseTestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			t.Run("Given jobs of the owner, another owner, no owner and another kind", func(t *testing.T) {
				t.Parallel()

				t.Run("Should count only the owner's jobs of that kind", func(t *testing.T) {
					t.Parallel()
					suite := WhenCountingJobsByOwnerBeforeEach(tc)
					defer WhenCountingJobsByOwnerAfterEach(suite)
					ctx := context.Background()
					alice := strings.ToLower(common_tests.RandomEthAddress().Hex())
					bob := strings.ToLower(common_tests.RandomEthAddress().Hex())
					assert.NoError(t, suite.sut.Create(ctx, model_builders.NewJobBuilder().
						WithKind(enums.JobKindA2ATask).
						WithOwnerId(alice).
						Build()))
					assert.NoError(t, suite.sut.Create(ctx, model_builders.NewJobBuilder().
						WithKind(enums.JobKindA2ATask).
						WithOwnerId(alice).
						WithConversationId("conversation-1").
						Build()))
					assert.NoError(t, suite.sut.Create(ctx, model_builders.NewJobBuilder().
						WithKind(enums.JobKindA2ATask).
						WithOwnerId(bob).
						Build()))
					assert.NoError(t, suite.sut.Create(ctx, model_builders.NewJobBuilder().
						WithKind(enums.JobKindA2ATask).
						Build()))
					assert.NoError(t, suite.sut.Create(ctx, model_builders.NewJobBuilder().
						WithKind("other").
						WithOwnerId(alice).
						Build()))

					total, err := suite.sut.CountByOwner(ctx, &job_repositories.JobOwnerFilter{
						Kind:    enums.JobKindA2ATask,
						OwnerId: alice,
					})

					assert.NoError(t, err)
					assert.Equal(t, int64(2), total)
				})
			})

			t.Run("Given the owner's jobs across conversations and a conversation id", func(t *testing.T) {
				t.Parallel()

				t.Run("Should count only that conversation's jobs", func(t *testing.T) {
					t.Parallel()
					suite := WhenCountingJobsByOwnerBeforeEach(tc)
					defer WhenCountingJobsByOwnerAfterEach(suite)
					ctx := context.Background()
					alice := strings.ToLower(common_tests.RandomEthAddress().Hex())
					assert.NoError(t, suite.sut.Create(ctx, model_builders.NewJobBuilder().
						WithKind(enums.JobKindA2ATask).
						WithOwnerId(alice).
						WithConversationId("conversation-1").
						Build()))
					assert.NoError(t, suite.sut.Create(ctx, model_builders.NewJobBuilder().
						WithKind(enums.JobKindA2ATask).
						WithOwnerId(alice).
						WithConversationId("conversation-2").
						Build()))
					assert.NoError(t, suite.sut.Create(ctx, model_builders.NewJobBuilder().
						WithKind(enums.JobKindA2ATask).
						WithOwnerId(alice).
						Build()))

					total, err := suite.sut.CountByOwner(ctx, &job_repositories.JobOwnerFilter{
						Kind:           enums.JobKindA2ATask,
						OwnerId:        alice,
						ConversationId: lo.ToPtr("conversation-1"),
					})

					assert.NoError(t, err)
					assert.Equal(t, int64(1), total)
				})
			})

			t.Run("Given the owner's jobs in several states and a state", func(t *testing.T) {
				t.Parallel()

				t.Run("Should count only the jobs in that state", func(t *testing.T) {
					t.Parallel()
					suite := WhenCountingJobsByOwnerBeforeEach(tc)
					defer WhenCountingJobsByOwnerAfterEach(suite)
					ctx := context.Background()
					alice := strings.ToLower(common_tests.RandomEthAddress().Hex())
					assert.NoError(t, suite.sut.Create(ctx, model_builders.NewJobBuilder().
						WithKind(enums.JobKindA2ATask).
						WithState(enums.JobStateWorking).
						WithOwnerId(alice).
						Build()))
					assert.NoError(t, suite.sut.Create(ctx, model_builders.NewJobBuilder().
						WithKind(enums.JobKindA2ATask).
						WithOwnerId(alice).
						Build()))
					assert.NoError(t, suite.sut.Create(ctx, model_builders.NewJobBuilder().
						WithKind(enums.JobKindA2ATask).
						WithState(enums.JobStateCompleted).
						WithOwnerId(alice).
						Build()))

					total, err := suite.sut.CountByOwner(ctx, &job_repositories.JobOwnerFilter{
						Kind:    enums.JobKindA2ATask,
						OwnerId: alice,
						State:   lo.ToPtr(enums.JobStateWorking),
					})

					assert.NoError(t, err)
					assert.Equal(t, int64(1), total)
				})
			})

			t.Run("Given jobs updated before and after an UpdatedAfter time", func(t *testing.T) {
				t.Parallel()

				t.Run("Should count only the jobs updated at or after it", func(t *testing.T) {
					t.Parallel()
					suite := WhenCountingJobsByOwnerBeforeEach(tc)
					defer WhenCountingJobsByOwnerAfterEach(suite)
					ctx := context.Background()
					alice := strings.ToLower(common_tests.RandomEthAddress().Hex())
					cutoff := time.Now().UTC().Truncate(time.Second)
					before := model_builders.NewJobBuilder().
						WithKind(enums.JobKindA2ATask).
						WithOwnerId(alice).
						Build()
					after := model_builders.NewJobBuilder().
						WithKind(enums.JobKindA2ATask).
						WithOwnerId(alice).
						Build()
					assert.NoError(t, suite.sut.Create(ctx, before))
					assert.NoError(t, suite.sut.Create(ctx, after))
					setJobColumns(t, suite.dbClient, before.Id, map[string]any{"updated_at": cutoff.Add(-time.Second)})
					setJobColumns(t, suite.dbClient, after.Id, map[string]any{"updated_at": cutoff.Add(time.Second)})

					total, err := suite.sut.CountByOwner(ctx, &job_repositories.JobOwnerFilter{
						Kind:         enums.JobKindA2ATask,
						OwnerId:      alice,
						UpdatedAfter: &cutoff,
					})

					assert.NoError(t, err)
					assert.Equal(t, int64(1), total)
				})
			})

			t.Run("Given the owner has no job", func(t *testing.T) {
				t.Parallel()

				t.Run("Should return a count of 0 and no error", func(t *testing.T) {
					t.Parallel()
					suite := WhenCountingJobsByOwnerBeforeEach(tc)
					defer WhenCountingJobsByOwnerAfterEach(suite)
					alice := strings.ToLower(common_tests.RandomEthAddress().Hex())

					total, err := suite.sut.CountByOwner(context.Background(), &job_repositories.JobOwnerFilter{
						Kind:    enums.JobKindA2ATask,
						OwnerId: alice,
					})

					assert.NoError(t, err)
					assert.Equal(t, int64(0), total)
				})
			})
		})
	}
}
