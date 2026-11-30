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

type WhenRequeuingJobTestingSuite struct {
	dbName                   string
	dbClient                 *runtime_db.DatabaseClient
	databaseContainerBuilder container_builders.DatabaseContainerBuilderInterface
	sut                      *repositories.JobRepository
}

func WhenRequeuingJobBeforeEach(tc *common_tests.DatabaseTestCase) *WhenRequeuingJobTestingSuite {
	databaseContainerBuilder, dbName, dbClient := newMigratedDatabase(tc)

	return &WhenRequeuingJobTestingSuite{
		dbName:                   dbName,
		dbClient:                 dbClient,
		databaseContainerBuilder: databaseContainerBuilder,
		sut:                      repositories.NewJobRepository(dbClient),
	}
}

func WhenRequeuingJobAfterEach(suite *WhenRequeuingJobTestingSuite) {
	_ = suite.dbClient.Close()
	suite.databaseContainerBuilder.DropDatabase(suite.dbName)
}

func (s *WhenRequeuingJobTestingSuite) claim(t *testing.T) *models.Job {
	t.Helper()
	assert.NoError(t, s.sut.Create(context.Background(), newTestJob("a")))
	job, err := s.sut.ClaimNext(context.Background(), []enums.JobKind{"a"}, time.Minute)
	assert.NoError(t, err)
	assert.NotNil(t, job)
	return job
}

func TestWhenRequeuingJob(t *testing.T) {
	t.Parallel()

	for _, tc := range common_tests.DatabaseTestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			t.Run("Given a job the replica still holds", func(t *testing.T) {
				t.Parallel()

				t.Run("Should free it without counting the attempt", func(t *testing.T) {
					t.Parallel()
					suite := WhenRequeuingJobBeforeEach(tc)
					defer WhenRequeuingJobAfterEach(suite)
					job := suite.claim(t)

					held, err := suite.sut.Requeue(context.Background(), job)

					assert.NoError(t, err)
					assert.True(t, held)
					stored, err := suite.sut.GetById(context.Background(), job.Id)
					assert.NoError(t, err)
					if assert.NotNil(t, stored) {
						assert.Equal(t, enums.JobStateSubmitted, stored.State)
						assert.Equal(t, 0, stored.Attempts)
						assert.Nil(t, stored.LeaseId)
					}
					again, err := suite.sut.ClaimNext(context.Background(), []enums.JobKind{"a"}, time.Minute)
					assert.NoError(t, err)
					assert.NotNil(t, again)
				})
			})

			t.Run("Given a job another replica took over", func(t *testing.T) {
				t.Parallel()

				t.Run("Should report it lost and leave the other replica's claim alone", func(t *testing.T) {
					t.Parallel()
					suite := WhenRequeuingJobBeforeEach(tc)
					defer WhenRequeuingJobAfterEach(suite)
					job := suite.claim(t)
					setJobColumns(t, suite.dbClient, job.Id, map[string]any{"lease_id": "another-replica"})

					held, err := suite.sut.Requeue(context.Background(), job)

					assert.NoError(t, err)
					assert.False(t, held)
					stored, err := suite.sut.GetById(context.Background(), job.Id)
					assert.NoError(t, err)
					if assert.NotNil(t, stored) && assert.NotNil(t, stored.LeaseId) {
						assert.Equal(t, enums.JobStateWorking, stored.State)
						assert.Equal(t, 1, stored.Attempts)
						assert.Equal(t, "another-replica", *stored.LeaseId)
					}
				})
			})

		})
	}
}
