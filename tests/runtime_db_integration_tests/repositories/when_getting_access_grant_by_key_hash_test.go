package repositories_test

import (
	"context"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/runtime_db"
	"github.com/6022-labs/agentic-agent-node/src/runtime_db/repositories"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/container_builders"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/model_builders"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/seeds"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

type WhenGettingAccessGrantByKeyHashTestingSuite struct {
	dbName                   string
	dbClient                 *runtime_db.DatabaseClient
	databaseContainerBuilder container_builders.DatabaseContainerBuilderInterface
	sut                      *repositories.AccessGrantRepository
}

func WhenGettingAccessGrantByKeyHashBeforeEach(
	tc *common_tests.DatabaseTestCase,
) *WhenGettingAccessGrantByKeyHashTestingSuite {
	databaseContainerBuilder, dbName, dbClient := newMigratedDatabase(tc)

	return &WhenGettingAccessGrantByKeyHashTestingSuite{
		dbName:                   dbName,
		dbClient:                 dbClient,
		databaseContainerBuilder: databaseContainerBuilder,
		sut:                      repositories.NewAccessGrantRepository(dbClient),
	}
}

func WhenGettingAccessGrantByKeyHashAfterEach(suite *WhenGettingAccessGrantByKeyHashTestingSuite) {
	_ = suite.dbClient.Close()
	suite.databaseContainerBuilder.DropDatabase(suite.dbName)
}

func TestWhenGettingAccessGrantByKeyHash(t *testing.T) {
	t.Parallel()

	for _, tc := range common_tests.DatabaseTestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			t.Run("Given the grant does not exist", func(t *testing.T) {
				t.Parallel()

				t.Run("Should return nil without error", func(t *testing.T) {
					t.Parallel()
					suite := WhenGettingAccessGrantByKeyHashBeforeEach(tc)
					defer WhenGettingAccessGrantByKeyHashAfterEach(suite)

					got, err := suite.sut.GetByKeyHash(context.Background(), "hash")
					assert.NoError(t, err)
					assert.Nil(t, got)
				})
			})

			t.Run("Given an API key with that hash", func(t *testing.T) {
				t.Parallel()

				t.Run("Should return the persisted row", func(t *testing.T) {
					t.Parallel()
					suite := WhenGettingAccessGrantByKeyHashBeforeEach(tc)
					defer WhenGettingAccessGrantByKeyHashAfterEach(suite)

					ctx := context.Background()
					agentId := uuid.New()
					seeds.SeedAgent(suite.dbClient, agentId)
					created, err := suite.sut.Create(
						ctx,
						model_builders.NewAccessGrantBuilder().WithAgentId(agentId).WithApiKey("hash").Build(),
					)
					assert.NoError(t, err)

					got, err := suite.sut.GetByKeyHash(ctx, "hash")
					assert.NoError(t, err)
					assert.Equal(t, created.Id, got.Id)
				})
			})
		})
	}
}
