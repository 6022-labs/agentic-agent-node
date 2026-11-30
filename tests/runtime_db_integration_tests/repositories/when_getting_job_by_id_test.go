package repositories_test

import (
	"context"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/models/enums"

	"github.com/6022-labs/agentic-agent-node/src/runtime_db"
	"github.com/6022-labs/agentic-agent-node/src/runtime_db/repositories"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/container_builders"
	"github.com/stretchr/testify/assert"
)

type WhenGettingJobByIdTestingSuite struct {
	dbName                   string
	dbClient                 *runtime_db.DatabaseClient
	databaseContainerBuilder container_builders.DatabaseContainerBuilderInterface
	sut                      *repositories.JobRepository
}

func WhenGettingJobByIdBeforeEach(tc *common_tests.DatabaseTestCase) *WhenGettingJobByIdTestingSuite {
	databaseContainerBuilder, dbName, dbClient := newMigratedDatabase(tc)

	return &WhenGettingJobByIdTestingSuite{
		dbName:                   dbName,
		dbClient:                 dbClient,
		databaseContainerBuilder: databaseContainerBuilder,
		sut:                      repositories.NewJobRepository(dbClient),
	}
}

func WhenGettingJobByIdAfterEach(suite *WhenGettingJobByIdTestingSuite) {
	_ = suite.dbClient.Close()
	suite.databaseContainerBuilder.DropDatabase(suite.dbName)
}

func TestWhenGettingJobById(t *testing.T) {
	t.Parallel()

	for _, tc := range common_tests.DatabaseTestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			t.Run("Given an existing job", func(t *testing.T) {
				t.Parallel()

				t.Run("Should return it", func(t *testing.T) {
					t.Parallel()
					suite := WhenGettingJobByIdBeforeEach(tc)
					defer WhenGettingJobByIdAfterEach(suite)
					job := newTestJob("a")
					assert.NoError(t, suite.sut.Create(context.Background(), job))

					stored, err := suite.sut.GetById(context.Background(), job.Id)

					assert.NoError(t, err)
					if assert.NotNil(t, stored) {
						assert.Equal(t, job.Id, stored.Id)
						assert.Equal(t, enums.JobKind("a"), stored.Kind)
					}
				})
			})

			t.Run("Given an id no job has", func(t *testing.T) {
				t.Parallel()

				t.Run("Should return nil without error", func(t *testing.T) {
					t.Parallel()
					suite := WhenGettingJobByIdBeforeEach(tc)
					defer WhenGettingJobByIdAfterEach(suite)

					stored, err := suite.sut.GetById(context.Background(), "missing")

					assert.NoError(t, err)
					assert.Nil(t, stored)
				})
			})
		})
	}
}
