package repositories_test

import (
	"context"
	"strings"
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

type WhenFinishingJobTestingSuite struct {
	dbName                   string
	dbClient                 *runtime_db.DatabaseClient
	databaseContainerBuilder container_builders.DatabaseContainerBuilderInterface
	sut                      *repositories.JobRepository
}

func WhenFinishingJobBeforeEach(tc *common_tests.DatabaseTestCase) *WhenFinishingJobTestingSuite {
	databaseContainerBuilder, dbName, dbClient := newMigratedDatabase(tc)

	return &WhenFinishingJobTestingSuite{
		dbName:                   dbName,
		dbClient:                 dbClient,
		databaseContainerBuilder: databaseContainerBuilder,
		sut:                      repositories.NewJobRepository(dbClient),
	}
}

func WhenFinishingJobAfterEach(suite *WhenFinishingJobTestingSuite) {
	_ = suite.dbClient.Close()
	suite.databaseContainerBuilder.DropDatabase(suite.dbName)
}

func (s *WhenFinishingJobTestingSuite) claim(t *testing.T) *models.Job {
	t.Helper()
	assert.NoError(t, s.sut.Create(context.Background(), newTestJob("a")))
	job, err := s.sut.ClaimNext(context.Background(), []enums.JobKind{"a"}, time.Minute)
	assert.NoError(t, err)
	assert.NotNil(t, job)
	return job
}

func TestWhenFinishingJob(t *testing.T) {
	t.Parallel()

	for _, tc := range common_tests.DatabaseTestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			t.Run("Given a job the replica still holds", func(t *testing.T) {
				t.Parallel()

				t.Run("Should record its outcome and free it", func(t *testing.T) {
					t.Parallel()
					suite := WhenFinishingJobBeforeEach(tc)
					defer WhenFinishingJobAfterEach(suite)
					job := suite.claim(t)
					result := `{"answer":42}`
					job.State, job.Result = enums.JobStateCompleted, &result

					held, err := suite.sut.Finish(context.Background(), job)

					assert.NoError(t, err)
					assert.True(t, held)
					stored, err := suite.sut.GetById(context.Background(), job.Id)
					assert.NoError(t, err)
					if assert.NotNil(t, stored) && assert.NotNil(t, stored.Result) {
						assert.Equal(t, enums.JobStateCompleted, stored.State)
						assert.Equal(t, result, *stored.Result)
						assert.Nil(t, stored.LeaseId)
						assert.Nil(t, stored.LeaseUntil)
						assert.NotNil(t, stored.FinishedAt)
					}
				})
			})

			t.Run("Given a job the replica held that failed", func(t *testing.T) {
				t.Parallel()

				t.Run("Should store its error", func(t *testing.T) {
					t.Parallel()
					suite := WhenFinishingJobBeforeEach(tc)
					defer WhenFinishingJobAfterEach(suite)
					job := suite.claim(t)
					message := strings.Repeat("e", 1024)
					job.State, job.Error = enums.JobStateFailed, &message

					held, err := suite.sut.Finish(context.Background(), job)

					assert.NoError(t, err)
					assert.True(t, held)
					stored, err := suite.sut.GetById(context.Background(), job.Id)
					assert.NoError(t, err)
					if assert.NotNil(t, stored) && assert.NotNil(t, stored.Error) {
						assert.Equal(t, enums.JobStateFailed, stored.State)
						assert.Equal(t, message, *stored.Error)
						assert.Nil(t, stored.Result)
					}
				})
			})

			t.Run("Given a job another replica took over", func(t *testing.T) {
				t.Parallel()

				t.Run("Should leave it untouched", func(t *testing.T) {
					t.Parallel()
					suite := WhenFinishingJobBeforeEach(tc)
					defer WhenFinishingJobAfterEach(suite)
					job := suite.claim(t)
					setJobColumns(t, suite.dbClient, job.Id, map[string]any{"lease_id": "another-replica"})
					job.State = enums.JobStateFailed

					held, err := suite.sut.Finish(context.Background(), job)

					assert.NoError(t, err)
					assert.False(t, held)
					stored, err := suite.sut.GetById(context.Background(), job.Id)
					assert.NoError(t, err)
					if assert.NotNil(t, stored) {
						assert.Equal(t, enums.JobStateWorking, stored.State)
					}
				})
			})

		})
	}
}
