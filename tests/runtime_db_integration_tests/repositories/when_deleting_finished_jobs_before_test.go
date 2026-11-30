package repositories_test

import (
	"context"
	"testing"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/runtime_db"
	"github.com/6022-labs/agentic-agent-node/src/runtime_db/repositories"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/container_builders"
	"github.com/stretchr/testify/assert"
)

type WhenDeletingFinishedJobsBeforeTestingSuite struct {
	dbName                   string
	dbClient                 *runtime_db.DatabaseClient
	databaseContainerBuilder container_builders.DatabaseContainerBuilderInterface
	sut                      *repositories.JobRepository
}

func WhenDeletingFinishedJobsBeforeBeforeEach(
	tc *common_tests.DatabaseTestCase,
) *WhenDeletingFinishedJobsBeforeTestingSuite {
	databaseContainerBuilder, dbName, dbClient := newMigratedDatabase(tc)

	return &WhenDeletingFinishedJobsBeforeTestingSuite{
		dbName:                   dbName,
		dbClient:                 dbClient,
		databaseContainerBuilder: databaseContainerBuilder,
		sut:                      repositories.NewJobRepository(dbClient),
	}
}

func WhenDeletingFinishedJobsBeforeAfterEach(suite *WhenDeletingFinishedJobsBeforeTestingSuite) {
	_ = suite.dbClient.Close()
	suite.databaseContainerBuilder.DropDatabase(suite.dbName)
}

func (s *WhenDeletingFinishedJobsBeforeTestingSuite) claim(t *testing.T) *models.Job {
	t.Helper()
	assert.NoError(t, s.sut.Create(context.Background(), newTestJob("a")))
	job, err := s.sut.ClaimNext(context.Background(), []enums.JobKind{"a"}, time.Minute)
	assert.NoError(t, err)
	assert.NotNil(t, job)
	return job
}

func TestWhenDeletingFinishedJobsBefore(t *testing.T) {
	t.Parallel()

	for _, tc := range common_tests.DatabaseTestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			t.Run("Given jobs finished before and after the cutoff, and one still due", func(t *testing.T) {
				t.Parallel()

				t.Run("Should delete only those finished before", func(t *testing.T) {
					t.Parallel()
					suite := WhenDeletingFinishedJobsBeforeBeforeEach(tc)
					defer WhenDeletingFinishedJobsBeforeAfterEach(suite)
					old := suite.claim(t)
					old.State = enums.JobStateCompleted
					_, err := suite.sut.Finish(context.Background(), old)
					assert.NoError(t, err)
					setJobColumns(t, suite.dbClient, old.Id, map[string]any{
						"finished_at": time.Now().UTC().Add(-48 * time.Hour).Truncate(time.Second),
					})
					recent := suite.claim(t)
					recent.State = enums.JobStateFailed
					_, err = suite.sut.Finish(context.Background(), recent)
					assert.NoError(t, err)
					due := newTestJob("a")
					assert.NoError(t, suite.sut.Create(context.Background(), due))

					err = suite.sut.DeleteFinishedBefore(context.Background(), time.Now().Add(-24*time.Hour))

					assert.NoError(t, err)
					storedOld, err := suite.sut.GetById(context.Background(), old.Id)
					assert.NoError(t, err)
					assert.Nil(t, storedOld)
					storedRecent, err := suite.sut.GetById(context.Background(), recent.Id)
					assert.NoError(t, err)
					assert.NotNil(t, storedRecent)
					storedDue, err := suite.sut.GetById(context.Background(), due.Id)
					assert.NoError(t, err)
					assert.NotNil(t, storedDue)
				})
			})

		})
	}
}
