package repositories_test

import (
	"context"
	"testing"

	job_models "github.com/6022-labs/agentic-agent-node/src/agent_job/models"
	"github.com/6022-labs/agentic-agent-node/src/runtime_db"
	"github.com/6022-labs/agentic-agent-node/src/runtime_db/repositories"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/container_builders"
	"github.com/stretchr/testify/assert"
)

type WhenCreatingJobOnceTestingSuite struct {
	dbName                   string
	dbClient                 *runtime_db.DatabaseClient
	databaseContainerBuilder container_builders.DatabaseContainerBuilderInterface
	sut                      *repositories.JobRepository
}

func WhenCreatingJobOnceBeforeEach(tc *common_tests.DatabaseTestCase) *WhenCreatingJobOnceTestingSuite {
	databaseContainerBuilder, dbName, dbClient := newMigratedDatabase(tc)

	return &WhenCreatingJobOnceTestingSuite{
		dbName:                   dbName,
		dbClient:                 dbClient,
		databaseContainerBuilder: databaseContainerBuilder,
		sut:                      repositories.NewJobRepository(dbClient),
	}
}

func WhenCreatingJobOnceAfterEach(suite *WhenCreatingJobOnceTestingSuite) {
	_ = suite.dbClient.Close()
	suite.databaseContainerBuilder.DropDatabase(suite.dbName)
}

func (s *WhenCreatingJobOnceTestingSuite) countJobs(t *testing.T) int64 {
	t.Helper()
	var count int64
	assert.NoError(t, s.dbClient.GetDB(context.Background()).Model(&job_models.Job{}).Count(&count).Error)
	return count
}

func TestWhenCreatingJobOnce(t *testing.T) {
	t.Parallel()

	for _, tc := range common_tests.DatabaseTestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			t.Run("Given an id never used", func(t *testing.T) {
				t.Parallel()

				t.Run("Should create the job and return it", func(t *testing.T) {
					t.Parallel()
					suite := WhenCreatingJobOnceBeforeEach(tc)
					defer WhenCreatingJobOnceAfterEach(suite)
					job := newTestJob("a")

					created, err := suite.sut.CreateOnce(context.Background(), job)

					assert.NoError(t, err)
					if assert.NotNil(t, created) {
						assert.Equal(t, job.Id, created.Id)
					}
					assert.Equal(t, int64(1), suite.countJobs(t))
				})
			})

			t.Run("Given an id already used", func(t *testing.T) {
				t.Parallel()

				t.Run("Should return the first job as stored and create no row", func(t *testing.T) {
					t.Parallel()
					suite := WhenCreatingJobOnceBeforeEach(tc)
					defer WhenCreatingJobOnceAfterEach(suite)
					first := newTestJob("a")
					first.Input = `{"n":1}`
					_, err := suite.sut.CreateOnce(context.Background(), first)
					assert.NoError(t, err)
					second := newTestJob("a")
					second.Id = first.Id
					second.Input = `{"n":2}`

					returned, err := suite.sut.CreateOnce(context.Background(), second)

					assert.NoError(t, err)
					if assert.NotNil(t, returned) {
						assert.Equal(t, `{"n":1}`, returned.Input)
					}
					assert.Equal(t, int64(1), suite.countJobs(t))
				})
			})
		})
	}
}
