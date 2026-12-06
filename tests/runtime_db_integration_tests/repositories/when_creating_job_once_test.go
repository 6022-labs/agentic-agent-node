package repositories_test

import (
	"context"
	"testing"
	"time"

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

				t.Run("Should create the job and return it as created", func(t *testing.T) {
					t.Parallel()
					suite := WhenCreatingJobOnceBeforeEach(tc)
					defer WhenCreatingJobOnceAfterEach(suite)
					job := newTestJob("a")

					stored, created, err := suite.sut.CreateOnce(context.Background(), job)

					assert.NoError(t, err)
					assert.True(t, created)
					if assert.NotNil(t, stored) {
						assert.Equal(t, job.Id, stored.Id)
					}
					assert.Equal(t, int64(1), suite.countJobs(t))
				})
			})

			t.Run("Given a job without timestamps", func(t *testing.T) {
				t.Parallel()

				t.Run("Should stamp created_at and updated_at in UTC whole seconds", func(t *testing.T) {
					t.Parallel()
					suite := WhenCreatingJobOnceBeforeEach(tc)
					defer WhenCreatingJobOnceAfterEach(suite)

					stored, _, err := suite.sut.CreateOnce(context.Background(), newTestJob("a"))

					assert.NoError(t, err)
					if assert.NotNil(t, stored) {
						assert.Equal(t, time.UTC, stored.UpdatedAt.Location())
						assert.Zero(t, stored.UpdatedAt.Nanosecond())
						assert.True(t, stored.CreatedAt.Equal(stored.UpdatedAt))
					}
				})
			})

			t.Run("Given an id already used", func(t *testing.T) {
				t.Parallel()

				t.Run("Should return the first job as stored, not created, and create no row", func(t *testing.T) {
					t.Parallel()
					suite := WhenCreatingJobOnceBeforeEach(tc)
					defer WhenCreatingJobOnceAfterEach(suite)
					first := newTestJob("a")
					first.Input = `{"n":1}`
					_, _, err := suite.sut.CreateOnce(context.Background(), first)
					assert.NoError(t, err)
					second := newTestJob("a")
					second.Id = first.Id
					second.Input = `{"n":2}`

					returned, created, err := suite.sut.CreateOnce(context.Background(), second)

					assert.NoError(t, err)
					assert.False(t, created)
					if assert.NotNil(t, returned) {
						assert.Equal(t, `{"n":1}`, returned.Input)
					}
					assert.Equal(t, int64(1), suite.countJobs(t))
				})
			})
		})
	}
}
