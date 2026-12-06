package repositories_test

import (
	"context"
	"testing"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/models/enums"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/models"
	"github.com/6022-labs/agentic-agent-node/src/runtime_db"
	"github.com/6022-labs/agentic-agent-node/src/runtime_db/repositories"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/container_builders"
	"github.com/stretchr/testify/assert"
)

type WhenRenewingJobLeaseTestingSuite struct {
	dbName                   string
	dbClient                 *runtime_db.DatabaseClient
	databaseContainerBuilder container_builders.DatabaseContainerBuilderInterface
	sut                      *repositories.JobRepository
}

func WhenRenewingJobLeaseBeforeEach(tc *common_tests.DatabaseTestCase) *WhenRenewingJobLeaseTestingSuite {
	databaseContainerBuilder, dbName, dbClient := newMigratedDatabase(tc)

	return &WhenRenewingJobLeaseTestingSuite{
		dbName:                   dbName,
		dbClient:                 dbClient,
		databaseContainerBuilder: databaseContainerBuilder,
		sut:                      repositories.NewJobRepository(dbClient),
	}
}

func WhenRenewingJobLeaseAfterEach(suite *WhenRenewingJobLeaseTestingSuite) {
	_ = suite.dbClient.Close()
	suite.databaseContainerBuilder.DropDatabase(suite.dbName)
}

func (s *WhenRenewingJobLeaseTestingSuite) claim(t *testing.T) *models.Job {
	t.Helper()
	assert.NoError(t, s.sut.Create(context.Background(), newTestJob("a")))
	job, err := s.sut.ClaimNext(context.Background(), []enums.JobKind{"a"}, time.Minute)
	assert.NoError(t, err)
	assert.NotNil(t, job)
	return job
}

func TestWhenRenewingJobLease(t *testing.T) {
	t.Parallel()

	for _, tc := range common_tests.DatabaseTestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			t.Run("Given a lease the replica still holds", func(t *testing.T) {
				t.Parallel()

				t.Run("Should extend it and return the job", func(t *testing.T) {
					t.Parallel()
					suite := WhenRenewingJobLeaseBeforeEach(tc)
					defer WhenRenewingJobLeaseAfterEach(suite)
					job := suite.claim(t)
					setJobColumns(t, suite.dbClient, job.Id, map[string]any{
						"lease_until": time.Now().UTC().Add(10 * time.Second).Truncate(time.Second),
					})

					current, err := suite.sut.RenewLease(context.Background(), job, time.Hour)

					assert.NoError(t, err)
					if assert.NotNil(t, current) && assert.NotNil(t, current.LeaseUntil) {
						assert.WithinDuration(t, time.Now().Add(time.Hour), *current.LeaseUntil, 5*time.Second)
					}
				})
			})

			t.Run("Given a job whose status last changed an hour ago", func(t *testing.T) {
				t.Parallel()

				t.Run("Should extend the lease without moving updated_at", func(t *testing.T) {
					t.Parallel()
					suite := WhenRenewingJobLeaseBeforeEach(tc)
					defer WhenRenewingJobLeaseAfterEach(suite)
					job := suite.claim(t)
					statusChangedAt := time.Now().UTC().Add(-time.Hour).Truncate(time.Second)
					setJobColumns(t, suite.dbClient, job.Id, map[string]any{"updated_at": statusChangedAt})

					current, err := suite.sut.RenewLease(context.Background(), job, time.Hour)

					assert.NoError(t, err)
					if assert.NotNil(t, current) {
						assert.True(t, statusChangedAt.Equal(current.UpdatedAt.UTC()))
					}
				})
			})

			t.Run("Given a lease renewed twice in a row", func(t *testing.T) {
				t.Parallel()

				t.Run("Should still report it held", func(t *testing.T) {
					t.Parallel()
					suite := WhenRenewingJobLeaseBeforeEach(tc)
					defer WhenRenewingJobLeaseAfterEach(suite)
					job := suite.claim(t)

					first, err := suite.sut.RenewLease(context.Background(), job, time.Minute)
					assert.NoError(t, err)
					second, err := suite.sut.RenewLease(context.Background(), job, time.Minute)

					assert.NoError(t, err)
					assert.NotNil(t, first)
					assert.NotNil(t, second)
				})
			})

			t.Run("Given a lease another replica took over", func(t *testing.T) {
				t.Parallel()

				t.Run("Should report it lost", func(t *testing.T) {
					t.Parallel()
					suite := WhenRenewingJobLeaseBeforeEach(tc)
					defer WhenRenewingJobLeaseAfterEach(suite)
					job := suite.claim(t)
					setJobColumns(t, suite.dbClient, job.Id, map[string]any{"lease_id": "another-replica"})

					current, err := suite.sut.RenewLease(context.Background(), job, time.Minute)

					assert.NoError(t, err)
					assert.Nil(t, current)
				})
			})

			t.Run("Given a running job someone asked to cancel", func(t *testing.T) {
				t.Parallel()

				t.Run("Should return it with the cancel flag", func(t *testing.T) {
					t.Parallel()
					suite := WhenRenewingJobLeaseBeforeEach(tc)
					defer WhenRenewingJobLeaseAfterEach(suite)
					job := suite.claim(t)
					_, err := suite.sut.RequestCancel(context.Background(), job.Id)
					assert.NoError(t, err)

					current, err := suite.sut.RenewLease(context.Background(), job, time.Minute)

					assert.NoError(t, err)
					if assert.NotNil(t, current) {
						assert.True(t, current.CancelRequested)
					}
				})
			})

		})
	}
}
