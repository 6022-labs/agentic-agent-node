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

type WhenSavingJobResultTestingSuite struct {
	dbName                   string
	dbClient                 *runtime_db.DatabaseClient
	databaseContainerBuilder container_builders.DatabaseContainerBuilderInterface
	sut                      *repositories.JobRepository
}

func WhenSavingJobResultBeforeEach(tc *common_tests.DatabaseTestCase) *WhenSavingJobResultTestingSuite {
	databaseContainerBuilder, dbName, dbClient := newMigratedDatabase(tc)

	return &WhenSavingJobResultTestingSuite{
		dbName:                   dbName,
		dbClient:                 dbClient,
		databaseContainerBuilder: databaseContainerBuilder,
		sut:                      repositories.NewJobRepository(dbClient),
	}
}

func WhenSavingJobResultAfterEach(suite *WhenSavingJobResultTestingSuite) {
	_ = suite.dbClient.Close()
	suite.databaseContainerBuilder.DropDatabase(suite.dbName)
}

func (s *WhenSavingJobResultTestingSuite) claim(t *testing.T) *models.Job {
	t.Helper()
	assert.NoError(t, s.sut.Create(context.Background(), newTestJob("a")))
	job, err := s.sut.ClaimNext(context.Background(), []enums.JobKind{"a"}, time.Minute)
	assert.NoError(t, err)
	assert.NotNil(t, job)
	return job
}

func TestWhenSavingJobResult(t *testing.T) {
	t.Parallel()

	for _, tc := range common_tests.DatabaseTestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			t.Run("Given a job the replica still holds", func(t *testing.T) {
				t.Parallel()

				t.Run("Should store the result and keep the job working", func(t *testing.T) {
					t.Parallel()
					suite := WhenSavingJobResultBeforeEach(tc)
					defer WhenSavingJobResultAfterEach(suite)
					job := suite.claim(t)
					result := `{"answer":42}`
					job.Result = &result

					held, err := suite.sut.SaveResult(context.Background(), job)

					assert.NoError(t, err)
					assert.True(t, held)
					stored, err := suite.sut.GetById(context.Background(), job.Id)
					assert.NoError(t, err)
					if assert.NotNil(t, stored) && assert.NotNil(t, stored.Result) {
						assert.Equal(t, result, *stored.Result)
						assert.Equal(t, enums.JobStateWorking, stored.State)
						assert.NotNil(t, stored.LeaseId)
						assert.Nil(t, stored.FinishedAt)
					}
				})
			})

			t.Run("Given a job another replica took over", func(t *testing.T) {
				t.Parallel()

				t.Run("Should return false and leave the row untouched", func(t *testing.T) {
					t.Parallel()
					suite := WhenSavingJobResultBeforeEach(tc)
					defer WhenSavingJobResultAfterEach(suite)
					job := suite.claim(t)
					setJobColumns(t, suite.dbClient, job.Id, map[string]any{"lease_id": "another-replica"})
					result := `{"answer":42}`
					job.Result = &result

					held, err := suite.sut.SaveResult(context.Background(), job)

					assert.NoError(t, err)
					assert.False(t, held)
					stored, err := suite.sut.GetById(context.Background(), job.Id)
					assert.NoError(t, err)
					if assert.NotNil(t, stored) {
						assert.Nil(t, stored.Result)
						assert.Equal(t, enums.JobStateWorking, stored.State)
					}
				})
			})
		})
	}
}
