package repositories_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/runtime_db"
	"github.com/6022-labs/agentic-agent-node/src/runtime_db/repositories"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/container_builders"
	"github.com/stretchr/testify/assert"
)

type WhenClaimingNextJobTestingSuite struct {
	dbName                   string
	dbClient                 *runtime_db.DatabaseClient
	databaseContainerBuilder container_builders.DatabaseContainerBuilderInterface
	sut                      *repositories.JobRepository
}

func WhenClaimingNextJobBeforeEach(tc *common_tests.DatabaseTestCase) *WhenClaimingNextJobTestingSuite {
	databaseContainerBuilder, dbName, dbClient := newMigratedDatabase(tc)

	return &WhenClaimingNextJobTestingSuite{
		dbName:                   dbName,
		dbClient:                 dbClient,
		databaseContainerBuilder: databaseContainerBuilder,
		sut:                      repositories.NewJobRepository(dbClient),
	}
}

func WhenClaimingNextJobAfterEach(suite *WhenClaimingNextJobTestingSuite) {
	_ = suite.dbClient.Close()
	suite.databaseContainerBuilder.DropDatabase(suite.dbName)
}

func TestWhenClaimingNextJob(t *testing.T) {
	t.Parallel()

	for _, tc := range common_tests.DatabaseTestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			t.Run("Given a due job nobody holds", func(t *testing.T) {
				t.Parallel()

				t.Run("Should lease it and count the attempt", func(t *testing.T) {
					t.Parallel()
					suite := WhenClaimingNextJobBeforeEach(tc)
					defer WhenClaimingNextJobAfterEach(suite)
					job := newTestJob("a")
					assert.NoError(t, suite.sut.Create(context.Background(), job))

					claimed, err := suite.sut.ClaimNext(context.Background(), []enums.JobKind{"a"}, time.Minute)

					assert.NoError(t, err)
					if assert.NotNil(t, claimed) {
						assert.Equal(t, job.Id, claimed.Id)
						assert.Equal(t, enums.JobStateWorking, claimed.State)
						assert.Equal(t, 1, claimed.Attempts)
						assert.NotNil(t, claimed.LeaseId)
						if assert.NotNil(t, claimed.LeaseUntil) {
							assert.WithinDuration(t, time.Now().Add(time.Minute), *claimed.LeaseUntil, 5*time.Second)
						}
					}
				})
			})

			t.Run("Given due jobs of several ages", func(t *testing.T) {
				t.Parallel()

				t.Run("Should lease the oldest first", func(t *testing.T) {
					t.Parallel()
					suite := WhenClaimingNextJobBeforeEach(tc)
					defer WhenClaimingNextJobAfterEach(suite)
					newer := newTestJob("a")
					newer.RunAfter = time.Now().Add(-time.Minute)
					older := newTestJob("a")
					older.RunAfter = time.Now().Add(-time.Hour)
					assert.NoError(t, suite.sut.Create(context.Background(), newer))
					assert.NoError(t, suite.sut.Create(context.Background(), older))

					claimed, err := suite.sut.ClaimNext(context.Background(), []enums.JobKind{"a"}, time.Minute)

					assert.NoError(t, err)
					if assert.NotNil(t, claimed) {
						assert.Equal(t, older.Id, claimed.Id)
					}
				})
			})

			t.Run("Given only jobs of another kind, not yet due, held or finished", func(t *testing.T) {
				t.Parallel()

				t.Run("Should return nil without error", func(t *testing.T) {
					t.Parallel()
					suite := WhenClaimingNextJobBeforeEach(tc)
					defer WhenClaimingNextJobAfterEach(suite)
					otherKind := newTestJob("b")
					notDue := newTestJob("a")
					notDue.RunAfter = time.Now().Add(time.Hour)
					held := newTestJob("a")
					finished := newTestJob("a")
					assert.NoError(t, suite.sut.Create(context.Background(), otherKind))
					assert.NoError(t, suite.sut.Create(context.Background(), notDue))
					assert.NoError(t, suite.sut.Create(context.Background(), held))
					assert.NoError(t, suite.sut.Create(context.Background(), finished))
					setJobColumns(t, suite.dbClient, held.Id, map[string]any{
						"state":       enums.JobStateWorking,
						"lease_id":    "another-replica",
						"lease_until": time.Now().UTC().Add(time.Hour).Truncate(time.Second),
					})
					setJobColumns(t, suite.dbClient, finished.Id, map[string]any{"state": enums.JobStateCompleted})

					claimed, err := suite.sut.ClaimNext(context.Background(), []enums.JobKind{"a"}, time.Minute)

					assert.NoError(t, err)
					assert.Nil(t, claimed)
				})
			})

			t.Run("Given a running job whose replica's lease expired", func(t *testing.T) {
				t.Parallel()

				t.Run("Should lease it again and count a second attempt", func(t *testing.T) {
					t.Parallel()
					suite := WhenClaimingNextJobBeforeEach(tc)
					defer WhenClaimingNextJobAfterEach(suite)
					job := newTestJob("a")
					assert.NoError(t, suite.sut.Create(context.Background(), job))
					setJobColumns(t, suite.dbClient, job.Id, map[string]any{
						"state":       enums.JobStateWorking,
						"attempts":    1,
						"lease_id":    "crashed-replica",
						"lease_until": time.Now().UTC().Add(-time.Minute).Truncate(time.Second),
					})

					claimed, err := suite.sut.ClaimNext(context.Background(), []enums.JobKind{"a"}, time.Minute)

					assert.NoError(t, err)
					if assert.NotNil(t, claimed) && assert.NotNil(t, claimed.LeaseId) {
						assert.Equal(t, 2, claimed.Attempts)
						assert.NotEqual(t, "crashed-replica", *claimed.LeaseId)
					}
				})
			})

			t.Run("Given the shortest lease another replica polls for", func(t *testing.T) {
				t.Parallel()

				t.Run("Should not hand it over before the lease has run its full length", func(t *testing.T) {
					t.Parallel()
					suite := WhenClaimingNextJobBeforeEach(tc)
					defer WhenClaimingNextJobAfterEach(suite)
					assert.NoError(t, suite.sut.Create(context.Background(), newTestJob("a")))
					const lease = 3 * time.Second
					claimedAt := time.Now()
					first, err := suite.sut.ClaimNext(context.Background(), []enums.JobKind{"a"}, lease)
					assert.NoError(t, err)
					assert.NotNil(t, first)

					var reclaimedAt time.Time
					for reclaimedAt.IsZero() && time.Since(claimedAt) < 3*lease {
						second, err := suite.sut.ClaimNext(context.Background(), []enums.JobKind{"a"}, lease)
						assert.NoError(t, err)
						if second != nil {
							reclaimedAt = time.Now()
						}
						time.Sleep(20 * time.Millisecond)
					}

					assert.False(t, reclaimedAt.IsZero())
					assert.GreaterOrEqual(t, reclaimedAt.Sub(claimedAt), lease)
				})
			})

			t.Run("Given replicas claiming one job at once", func(t *testing.T) {
				t.Parallel()

				t.Run("Should lease it to exactly one", func(t *testing.T) {
					t.Parallel()
					suite := WhenClaimingNextJobBeforeEach(tc)
					defer WhenClaimingNextJobAfterEach(suite)
					assert.NoError(t, suite.sut.Create(context.Background(), newTestJob("a")))

					var wg sync.WaitGroup
					var mu sync.Mutex
					winners := 0
					for range 8 {
						wg.Go(func() {
							claimed, err := suite.sut.ClaimNext(context.Background(), []enums.JobKind{"a"}, time.Minute)
							assert.NoError(t, err)
							if claimed != nil {
								mu.Lock()
								winners++
								mu.Unlock()
							}
						})
					}
					wg.Wait()

					assert.Equal(t, 1, winners)
				})
			})
		})
	}
}
