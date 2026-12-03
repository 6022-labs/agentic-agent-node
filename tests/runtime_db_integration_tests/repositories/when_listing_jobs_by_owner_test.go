package repositories_test

import (
	"context"
	"strings"
	"testing"
	"time"

	job_repositories "github.com/6022-labs/agentic-agent-node/src/agent_job/repositories"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/runtime_db"
	"github.com/6022-labs/agentic-agent-node/src/runtime_db/repositories"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/container_builders"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/model_builders"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

type WhenListingJobsByOwnerTestingSuite struct {
	dbName                   string
	dbClient                 *runtime_db.DatabaseClient
	databaseContainerBuilder container_builders.DatabaseContainerBuilderInterface
	sut                      *repositories.JobRepository
}

func WhenListingJobsByOwnerBeforeEach(tc *common_tests.DatabaseTestCase) *WhenListingJobsByOwnerTestingSuite {
	databaseContainerBuilder, dbName, dbClient := newMigratedDatabase(tc)

	return &WhenListingJobsByOwnerTestingSuite{
		dbName:                   dbName,
		dbClient:                 dbClient,
		databaseContainerBuilder: databaseContainerBuilder,
		sut:                      repositories.NewJobRepository(dbClient),
	}
}

func WhenListingJobsByOwnerAfterEach(suite *WhenListingJobsByOwnerTestingSuite) {
	_ = suite.dbClient.Close()
	suite.databaseContainerBuilder.DropDatabase(suite.dbName)
}

func (s *WhenListingJobsByOwnerTestingSuite) seed(t *testing.T, job *models.Job, createdAt time.Time) {
	t.Helper()
	assert.NoError(t, s.sut.Create(context.Background(), job))
	setJobColumns(t, s.dbClient, job.Id, map[string]any{"created_at": createdAt})
}

func (s *WhenListingJobsByOwnerTestingSuite) ids(jobs []models.Job) []string {
	return lo.Map(jobs, func(job models.Job, _ int) string { return job.Id })
}

func TestWhenListingJobsByOwner(t *testing.T) {
	t.Parallel()

	for _, tc := range common_tests.DatabaseTestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			t.Run("Given jobs of the owner, another owner, no owner and another kind", func(t *testing.T) {
				t.Parallel()

				t.Run("Should list only the owner's jobs of that kind", func(t *testing.T) {
					t.Parallel()
					suite := WhenListingJobsByOwnerBeforeEach(tc)
					defer WhenListingJobsByOwnerAfterEach(suite)
					alice := strings.ToLower(common_tests.RandomEthAddress().Hex())
					bob := strings.ToLower(common_tests.RandomEthAddress().Hex())
					createdAt := time.Now().UTC().Truncate(time.Second)
					suite.seed(t, model_builders.NewJobBuilder().
						WithId("alice-1").
						WithKind(enums.JobKindA2ATask).
						WithOwnerId(alice).
						Build(), createdAt)
					suite.seed(t, model_builders.NewJobBuilder().
						WithId("alice-2").
						WithKind(enums.JobKindA2ATask).
						WithOwnerId(alice).
						WithConversationId("conversation-1").
						Build(), createdAt.Add(-time.Second))
					suite.seed(t, model_builders.NewJobBuilder().
						WithId("bob-1").
						WithKind(enums.JobKindA2ATask).
						WithOwnerId(bob).
						Build(), createdAt.Add(-2*time.Second))
					suite.seed(t, model_builders.NewJobBuilder().
						WithId("caller-less").
						WithKind(enums.JobKindA2ATask).
						Build(), createdAt.Add(-3*time.Second))
					suite.seed(t, model_builders.NewJobBuilder().
						WithId("alice-other-kind").
						WithKind("other").
						WithOwnerId(alice).
						Build(), createdAt.Add(-4*time.Second))

					jobs, err := suite.sut.ListByOwner(context.Background(), &job_repositories.JobOwnerFilter{
						Kind:    enums.JobKindA2ATask,
						OwnerId: alice,
					}, 0, 10)

					assert.NoError(t, err)
					assert.Equal(t, []string{"alice-1", "alice-2"}, suite.ids(jobs))
				})
			})

			t.Run("Given the owner's jobs across conversations and a conversation id", func(t *testing.T) {
				t.Parallel()

				t.Run("Should return only that conversation's jobs", func(t *testing.T) {
					t.Parallel()
					suite := WhenListingJobsByOwnerBeforeEach(tc)
					defer WhenListingJobsByOwnerAfterEach(suite)
					alice := strings.ToLower(common_tests.RandomEthAddress().Hex())
					createdAt := time.Now().UTC().Truncate(time.Second)
					suite.seed(t, model_builders.NewJobBuilder().
						WithId("in-conversation").
						WithKind(enums.JobKindA2ATask).
						WithOwnerId(alice).
						WithConversationId("conversation-1").
						Build(), createdAt)
					suite.seed(t, model_builders.NewJobBuilder().
						WithId("other-conversation").
						WithKind(enums.JobKindA2ATask).
						WithOwnerId(alice).
						WithConversationId("conversation-2").
						Build(), createdAt.Add(-time.Second))
					suite.seed(t, model_builders.NewJobBuilder().
						WithId("no-conversation").
						WithKind(enums.JobKindA2ATask).
						WithOwnerId(alice).
						Build(), createdAt.Add(-2*time.Second))

					jobs, err := suite.sut.ListByOwner(context.Background(), &job_repositories.JobOwnerFilter{
						Kind:           enums.JobKindA2ATask,
						OwnerId:        alice,
						ConversationId: lo.ToPtr("conversation-1"),
					}, 0, 10)

					assert.NoError(t, err)
					assert.Equal(t, []string{"in-conversation"}, suite.ids(jobs))
				})
			})

			t.Run("Given the owner's jobs in several states and a state", func(t *testing.T) {
				t.Parallel()

				t.Run("Should return only the jobs in that state", func(t *testing.T) {
					t.Parallel()
					suite := WhenListingJobsByOwnerBeforeEach(tc)
					defer WhenListingJobsByOwnerAfterEach(suite)
					alice := strings.ToLower(common_tests.RandomEthAddress().Hex())
					createdAt := time.Now().UTC().Truncate(time.Second)
					suite.seed(t, model_builders.NewJobBuilder().
						WithId("working").
						WithKind(enums.JobKindA2ATask).
						WithState(enums.JobStateWorking).
						WithOwnerId(alice).
						Build(), createdAt)
					suite.seed(t, model_builders.NewJobBuilder().
						WithId("submitted").
						WithKind(enums.JobKindA2ATask).
						WithOwnerId(alice).
						Build(), createdAt.Add(-time.Second))
					suite.seed(t, model_builders.NewJobBuilder().
						WithId("completed").
						WithKind(enums.JobKindA2ATask).
						WithState(enums.JobStateCompleted).
						WithOwnerId(alice).
						Build(), createdAt.Add(-2*time.Second))

					jobs, err := suite.sut.ListByOwner(context.Background(), &job_repositories.JobOwnerFilter{
						Kind:    enums.JobKindA2ATask,
						OwnerId: alice,
						State:   lo.ToPtr(enums.JobStateWorking),
					}, 0, 10)

					assert.NoError(t, err)
					assert.Equal(t, []string{"working"}, suite.ids(jobs))
				})
			})

			t.Run("Given jobs with distinct creation times", func(t *testing.T) {
				t.Parallel()

				t.Run("Should return the newest first", func(t *testing.T) {
					t.Parallel()
					suite := WhenListingJobsByOwnerBeforeEach(tc)
					defer WhenListingJobsByOwnerAfterEach(suite)
					alice := strings.ToLower(common_tests.RandomEthAddress().Hex())
					createdAt := time.Now().UTC().Truncate(time.Second)
					suite.seed(t, model_builders.NewJobBuilder().
						WithId("middle").
						WithKind(enums.JobKindA2ATask).
						WithOwnerId(alice).
						Build(), createdAt.Add(-time.Second))
					suite.seed(t, model_builders.NewJobBuilder().
						WithId("oldest").
						WithKind(enums.JobKindA2ATask).
						WithOwnerId(alice).
						Build(), createdAt.Add(-2*time.Second))
					suite.seed(t, model_builders.NewJobBuilder().
						WithId("newest").
						WithKind(enums.JobKindA2ATask).
						WithOwnerId(alice).
						Build(), createdAt)

					jobs, err := suite.sut.ListByOwner(context.Background(), &job_repositories.JobOwnerFilter{
						Kind:    enums.JobKindA2ATask,
						OwnerId: alice,
					}, 0, 10)

					assert.NoError(t, err)
					assert.Equal(t, []string{"newest", "middle", "oldest"}, suite.ids(jobs))
				})
			})

			t.Run("Given jobs created in the same second", func(t *testing.T) {
				t.Parallel()

				t.Run("Should order them by id DESC", func(t *testing.T) {
					t.Parallel()
					suite := WhenListingJobsByOwnerBeforeEach(tc)
					defer WhenListingJobsByOwnerAfterEach(suite)
					alice := strings.ToLower(common_tests.RandomEthAddress().Hex())
					createdAt := time.Now().UTC().Truncate(time.Second)
					suite.seed(t, model_builders.NewJobBuilder().
						WithId("job-b").
						WithKind(enums.JobKindA2ATask).
						WithOwnerId(alice).
						Build(), createdAt)
					suite.seed(t, model_builders.NewJobBuilder().
						WithId("job-a").
						WithKind(enums.JobKindA2ATask).
						WithOwnerId(alice).
						Build(), createdAt)
					suite.seed(t, model_builders.NewJobBuilder().
						WithId("job-c").
						WithKind(enums.JobKindA2ATask).
						WithOwnerId(alice).
						Build(), createdAt)

					jobs, err := suite.sut.ListByOwner(context.Background(), &job_repositories.JobOwnerFilter{
						Kind:    enums.JobKindA2ATask,
						OwnerId: alice,
					}, 0, 10)

					assert.NoError(t, err)
					assert.Equal(t, []string{"job-c", "job-b", "job-a"}, suite.ids(jobs))
				})
			})

			t.Run("Given three jobs", func(t *testing.T) {
				t.Parallel()

				seed := func(t *testing.T, suite *WhenListingJobsByOwnerTestingSuite, ownerId string) {
					createdAt := time.Now().UTC().Truncate(time.Second)
					suite.seed(t, model_builders.NewJobBuilder().
						WithId("a").
						WithKind(enums.JobKindA2ATask).
						WithOwnerId(ownerId).
						Build(), createdAt)
					suite.seed(t, model_builders.NewJobBuilder().
						WithId("b").
						WithKind(enums.JobKindA2ATask).
						WithOwnerId(ownerId).
						Build(), createdAt.Add(-time.Second))
					suite.seed(t, model_builders.NewJobBuilder().
						WithId("c").
						WithKind(enums.JobKindA2ATask).
						WithOwnerId(ownerId).
						Build(), createdAt.Add(-2*time.Second))
				}

				t.Run("Should return the first page", func(t *testing.T) {
					t.Parallel()
					suite := WhenListingJobsByOwnerBeforeEach(tc)
					defer WhenListingJobsByOwnerAfterEach(suite)
					alice := strings.ToLower(common_tests.RandomEthAddress().Hex())
					seed(t, suite, alice)

					firstPage, err := suite.sut.ListByOwner(context.Background(), &job_repositories.JobOwnerFilter{
						Kind:    enums.JobKindA2ATask,
						OwnerId: alice,
					}, 0, 2)

					assert.NoError(t, err)
					assert.Equal(t, []string{"a", "b"}, suite.ids(firstPage))
				})

				t.Run("Should return the remaining rows on the second page", func(t *testing.T) {
					t.Parallel()
					suite := WhenListingJobsByOwnerBeforeEach(tc)
					defer WhenListingJobsByOwnerAfterEach(suite)
					alice := strings.ToLower(common_tests.RandomEthAddress().Hex())
					seed(t, suite, alice)

					secondPage, err := suite.sut.ListByOwner(context.Background(), &job_repositories.JobOwnerFilter{
						Kind:    enums.JobKindA2ATask,
						OwnerId: alice,
					}, 2, 2)

					assert.NoError(t, err)
					assert.Equal(t, []string{"c"}, suite.ids(secondPage))
				})

				t.Run("Given an offset past the end", func(t *testing.T) {
					t.Parallel()

					t.Run("Should return an empty list and no error", func(t *testing.T) {
						t.Parallel()
						suite := WhenListingJobsByOwnerBeforeEach(tc)
						defer WhenListingJobsByOwnerAfterEach(suite)
						alice := strings.ToLower(common_tests.RandomEthAddress().Hex())
						seed(t, suite, alice)

						jobs, err := suite.sut.ListByOwner(context.Background(), &job_repositories.JobOwnerFilter{
							Kind:    enums.JobKindA2ATask,
							OwnerId: alice,
						}, 99, 2)

						assert.NoError(t, err)
						assert.Empty(t, jobs)
					})
				})
			})

			t.Run("Given the owner has no job", func(t *testing.T) {
				t.Parallel()

				t.Run("Should return an empty list and no error", func(t *testing.T) {
					t.Parallel()
					suite := WhenListingJobsByOwnerBeforeEach(tc)
					defer WhenListingJobsByOwnerAfterEach(suite)
					alice := strings.ToLower(common_tests.RandomEthAddress().Hex())

					jobs, err := suite.sut.ListByOwner(context.Background(), &job_repositories.JobOwnerFilter{
						Kind:    enums.JobKindA2ATask,
						OwnerId: alice,
					}, 0, 10)

					assert.NoError(t, err)
					assert.Empty(t, jobs)
				})
			})
		})
	}
}
