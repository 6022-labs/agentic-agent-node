package repositories_test

import (
	"context"
	"testing"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/runtime_db"
	"github.com/6022-labs/agentic-agent-node/src/runtime_db/repositories"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/container_builders"
	"github.com/stretchr/testify/assert"
)

type WhenCreatingJobTestingSuite struct {
	dbName                   string
	dbClient                 *runtime_db.DatabaseClient
	databaseContainerBuilder container_builders.DatabaseContainerBuilderInterface
	sut                      *repositories.JobRepository
}

func WhenCreatingJobBeforeEach(tc *common_tests.DatabaseTestCase) *WhenCreatingJobTestingSuite {
	databaseContainerBuilder, dbName, dbClient := newMigratedDatabase(tc)

	return &WhenCreatingJobTestingSuite{
		dbName:                   dbName,
		dbClient:                 dbClient,
		databaseContainerBuilder: databaseContainerBuilder,
		sut:                      repositories.NewJobRepository(dbClient),
	}
}

func WhenCreatingJobAfterEach(suite *WhenCreatingJobTestingSuite) {
	_ = suite.dbClient.Close()
	suite.databaseContainerBuilder.DropDatabase(suite.dbName)
}

func TestWhenCreatingJob(t *testing.T) {
	t.Parallel()

	for _, tc := range common_tests.DatabaseTestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			t.Run("Given a job without a due time", func(t *testing.T) {
				t.Parallel()

				t.Run("Should store it submitted and due now, readable by its id", func(t *testing.T) {
					t.Parallel()
					suite := WhenCreatingJobBeforeEach(tc)
					defer WhenCreatingJobAfterEach(suite)
					job := newTestJob("a")

					err := suite.sut.Create(context.Background(), job)

					assert.NoError(t, err)
					stored, err := suite.sut.GetById(context.Background(), job.Id)
					assert.NoError(t, err)
					if assert.NotNil(t, stored) {
						assert.Equal(t, enums.JobStateSubmitted, stored.State)
						assert.Equal(t, `{"n":1}`, stored.Input)
						assert.Zero(t, stored.RunAfter.Nanosecond())
						assert.WithinDuration(t, time.Now(), stored.RunAfter, 5*time.Second)
					}
				})
			})

			t.Run("Given a job due later, in another zone and with sub-second precision", func(t *testing.T) {
				t.Parallel()

				t.Run("Should store its due time in whole seconds", func(t *testing.T) {
					t.Parallel()
					suite := WhenCreatingJobBeforeEach(tc)
					defer WhenCreatingJobAfterEach(suite)
					runAfter := time.Now().Add(time.Hour).In(time.FixedZone("UTC+5", 5*3600))
					job := newTestJob("a")
					job.RunAfter = runAfter

					err := suite.sut.Create(context.Background(), job)

					assert.NoError(t, err)
					stored, err := suite.sut.GetById(context.Background(), job.Id)
					assert.NoError(t, err)
					if assert.NotNil(t, stored) {
						assert.True(t, runAfter.Truncate(time.Second).Equal(stored.RunAfter))
					}
				})
			})
		})
	}
}
