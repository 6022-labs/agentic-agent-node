package repositories_test

import (
	"context"
	"strings"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/runtime_db"
	"github.com/6022-labs/agentic-agent-node/src/runtime_db/repositories"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/container_builders"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/model_builders"
	"github.com/stretchr/testify/assert"
)

type WhenGettingJobByOwnerTestingSuite struct {
	dbName                   string
	dbClient                 *runtime_db.DatabaseClient
	databaseContainerBuilder container_builders.DatabaseContainerBuilderInterface
	sut                      *repositories.JobRepository
}

func WhenGettingJobByOwnerBeforeEach(tc *common_tests.DatabaseTestCase) *WhenGettingJobByOwnerTestingSuite {
	databaseContainerBuilder, dbName, dbClient := newMigratedDatabase(tc)

	return &WhenGettingJobByOwnerTestingSuite{
		dbName:                   dbName,
		dbClient:                 dbClient,
		databaseContainerBuilder: databaseContainerBuilder,
		sut:                      repositories.NewJobRepository(dbClient),
	}
}

func WhenGettingJobByOwnerAfterEach(suite *WhenGettingJobByOwnerTestingSuite) {
	_ = suite.dbClient.Close()
	suite.databaseContainerBuilder.DropDatabase(suite.dbName)
}

func TestWhenGettingJobByOwner(t *testing.T) {
	t.Parallel()

	for _, tc := range common_tests.DatabaseTestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			t.Run("Given a job the owner submitted", func(t *testing.T) {
				t.Parallel()

				t.Run("Should return the job", func(t *testing.T) {
					t.Parallel()
					suite := WhenGettingJobByOwnerBeforeEach(tc)
					defer WhenGettingJobByOwnerAfterEach(suite)
					alice := strings.ToLower(common_tests.RandomEthAddress().Hex())
					job := model_builders.NewJobBuilder().WithKind(enums.JobKindA2ATask).WithOwnerId(alice).Build()
					assert.NoError(t, suite.sut.Create(context.Background(), job))

					found, err := suite.sut.GetByOwner(context.Background(), job.Id, alice)

					assert.NoError(t, err)
					if assert.NotNil(t, found) {
						assert.Equal(t, job.Id, found.Id)
					}
				})
			})

			t.Run("Given a job another owner submitted", func(t *testing.T) {
				t.Parallel()

				t.Run("Should return nil and no error", func(t *testing.T) {
					t.Parallel()
					suite := WhenGettingJobByOwnerBeforeEach(tc)
					defer WhenGettingJobByOwnerAfterEach(suite)
					alice := strings.ToLower(common_tests.RandomEthAddress().Hex())
					bob := strings.ToLower(common_tests.RandomEthAddress().Hex())
					job := model_builders.NewJobBuilder().WithKind(enums.JobKindA2ATask).WithOwnerId(bob).Build()
					assert.NoError(t, suite.sut.Create(context.Background(), job))

					found, err := suite.sut.GetByOwner(context.Background(), job.Id, alice)

					assert.NoError(t, err)
					assert.Nil(t, found)
				})
			})

			t.Run("Given a job without an owner", func(t *testing.T) {
				t.Parallel()

				t.Run("Should return nil and no error", func(t *testing.T) {
					t.Parallel()
					suite := WhenGettingJobByOwnerBeforeEach(tc)
					defer WhenGettingJobByOwnerAfterEach(suite)
					alice := strings.ToLower(common_tests.RandomEthAddress().Hex())
					job := newTestJob(enums.JobKindA2ATask)
					assert.NoError(t, suite.sut.Create(context.Background(), job))

					found, err := suite.sut.GetByOwner(context.Background(), job.Id, alice)

					assert.NoError(t, err)
					assert.Nil(t, found)
				})
			})

			t.Run("Given an unknown id", func(t *testing.T) {
				t.Parallel()

				t.Run("Should return nil and no error", func(t *testing.T) {
					t.Parallel()
					suite := WhenGettingJobByOwnerBeforeEach(tc)
					defer WhenGettingJobByOwnerAfterEach(suite)
					alice := strings.ToLower(common_tests.RandomEthAddress().Hex())

					found, err := suite.sut.GetByOwner(context.Background(), "missing", alice)

					assert.NoError(t, err)
					assert.Nil(t, found)
				})
			})
		})
	}
}
