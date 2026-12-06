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

type WhenRequestingJobCancelTestingSuite struct {
	dbName                   string
	dbClient                 *runtime_db.DatabaseClient
	databaseContainerBuilder container_builders.DatabaseContainerBuilderInterface
	sut                      *repositories.JobRepository
}

func WhenRequestingJobCancelBeforeEach(tc *common_tests.DatabaseTestCase) *WhenRequestingJobCancelTestingSuite {
	databaseContainerBuilder, dbName, dbClient := newMigratedDatabase(tc)

	return &WhenRequestingJobCancelTestingSuite{
		dbName:                   dbName,
		dbClient:                 dbClient,
		databaseContainerBuilder: databaseContainerBuilder,
		sut:                      repositories.NewJobRepository(dbClient),
	}
}

func WhenRequestingJobCancelAfterEach(suite *WhenRequestingJobCancelTestingSuite) {
	_ = suite.dbClient.Close()
	suite.databaseContainerBuilder.DropDatabase(suite.dbName)
}

func (s *WhenRequestingJobCancelTestingSuite) claim(t *testing.T) *models.Job {
	t.Helper()
	assert.NoError(t, s.sut.Create(context.Background(), newTestJob("a")))
	job, err := s.sut.ClaimNext(context.Background(), []enums.JobKind{"a"}, time.Minute)
	assert.NoError(t, err)
	assert.NotNil(t, job)
	return job
}

func TestWhenRequestingJobCancel(t *testing.T) {
	t.Parallel()

	for _, tc := range common_tests.DatabaseTestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			t.Run("Given a job not started yet", func(t *testing.T) {
				t.Parallel()

				t.Run("Should cancel it at once", func(t *testing.T) {
					t.Parallel()
					suite := WhenRequestingJobCancelBeforeEach(tc)
					defer WhenRequestingJobCancelAfterEach(suite)
					job := newTestJob("a")
					assert.NoError(t, suite.sut.Create(context.Background(), job))

					canceled, err := suite.sut.RequestCancel(context.Background(), job.Id)

					assert.NoError(t, err)
					assert.True(t, canceled)
					stored, err := suite.sut.GetById(context.Background(), job.Id)
					assert.NoError(t, err)
					if assert.NotNil(t, stored) {
						assert.Equal(t, enums.JobStateCanceled, stored.State)
						assert.NotNil(t, stored.FinishedAt)
					}
					claimed, err := suite.sut.ClaimNext(context.Background(), []enums.JobKind{"a"}, time.Minute)
					assert.NoError(t, err)
					assert.Nil(t, claimed)
				})
			})

			t.Run("Given a job not started yet, asked to cancel twice", func(t *testing.T) {
				t.Parallel()

				t.Run("Should report it canceled both times", func(t *testing.T) {
					t.Parallel()
					suite := WhenRequestingJobCancelBeforeEach(tc)
					defer WhenRequestingJobCancelAfterEach(suite)
					job := newTestJob("a")
					assert.NoError(t, suite.sut.Create(context.Background(), job))

					first, err := suite.sut.RequestCancel(context.Background(), job.Id)
					assert.NoError(t, err)
					second, err := suite.sut.RequestCancel(context.Background(), job.Id)

					assert.NoError(t, err)
					assert.True(t, first)
					assert.True(t, second)
				})
			})

			t.Run("Given a running job", func(t *testing.T) {
				t.Parallel()

				t.Run("Should flag it for its replica", func(t *testing.T) {
					t.Parallel()
					suite := WhenRequestingJobCancelBeforeEach(tc)
					defer WhenRequestingJobCancelAfterEach(suite)
					job := suite.claim(t)

					canceled, err := suite.sut.RequestCancel(context.Background(), job.Id)

					assert.NoError(t, err)
					assert.True(t, canceled)
					stored, err := suite.sut.GetById(context.Background(), job.Id)
					assert.NoError(t, err)
					if assert.NotNil(t, stored) {
						assert.Equal(t, enums.JobStateWorking, stored.State)
						assert.True(t, stored.CancelRequested)
					}
				})
			})

			t.Run("Given a running job whose status last changed an hour ago", func(t *testing.T) {
				t.Parallel()

				t.Run("Should flag it without moving updated_at", func(t *testing.T) {
					t.Parallel()
					suite := WhenRequestingJobCancelBeforeEach(tc)
					defer WhenRequestingJobCancelAfterEach(suite)
					job := suite.claim(t)
					statusChangedAt := time.Now().UTC().Add(-time.Hour).Truncate(time.Second)
					setJobColumns(t, suite.dbClient, job.Id, map[string]any{"updated_at": statusChangedAt})

					_, err := suite.sut.RequestCancel(context.Background(), job.Id)

					assert.NoError(t, err)
					stored, err := suite.sut.GetById(context.Background(), job.Id)
					assert.NoError(t, err)
					if assert.NotNil(t, stored) {
						assert.True(t, stored.CancelRequested)
						assert.True(t, statusChangedAt.Equal(stored.UpdatedAt.UTC()))
					}
				})
			})

			t.Run("Given a running job asked to cancel twice", func(t *testing.T) {
				t.Parallel()

				t.Run("Should report it canceling both times", func(t *testing.T) {
					t.Parallel()
					suite := WhenRequestingJobCancelBeforeEach(tc)
					defer WhenRequestingJobCancelAfterEach(suite)
					job := suite.claim(t)

					first, err := suite.sut.RequestCancel(context.Background(), job.Id)
					assert.NoError(t, err)
					second, err := suite.sut.RequestCancel(context.Background(), job.Id)

					assert.NoError(t, err)
					assert.True(t, first)
					assert.True(t, second)
				})
			})

			t.Run("Given a finished job", func(t *testing.T) {
				t.Parallel()

				t.Run("Should report it not canceled", func(t *testing.T) {
					t.Parallel()
					suite := WhenRequestingJobCancelBeforeEach(tc)
					defer WhenRequestingJobCancelAfterEach(suite)
					job := suite.claim(t)
					job.State = enums.JobStateCompleted
					_, err := suite.sut.Finish(context.Background(), job)
					assert.NoError(t, err)

					canceled, err := suite.sut.RequestCancel(context.Background(), job.Id)

					assert.NoError(t, err)
					assert.False(t, canceled)
				})
			})

			t.Run("Given an unknown job", func(t *testing.T) {
				t.Parallel()

				t.Run("Should report it not canceled", func(t *testing.T) {
					t.Parallel()
					suite := WhenRequestingJobCancelBeforeEach(tc)
					defer WhenRequestingJobCancelAfterEach(suite)

					canceled, err := suite.sut.RequestCancel(context.Background(), "missing")

					assert.NoError(t, err)
					assert.False(t, canceled)
				})
			})
		})
	}
}
