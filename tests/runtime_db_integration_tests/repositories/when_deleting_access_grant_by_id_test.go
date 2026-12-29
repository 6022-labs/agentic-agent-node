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

type WhenDeletingAccessGrantByIdTestingSuite struct {
	dbName                   string
	dbClient                 *runtime_db.DatabaseClient
	databaseContainerBuilder container_builders.DatabaseContainerBuilderInterface
	sut                      *repositories.AccessGrantRepository
}

func WhenDeletingAccessGrantByIdBeforeEach(tc *common_tests.DatabaseTestCase) *WhenDeletingAccessGrantByIdTestingSuite {
	databaseContainerBuilder, dbName, dbClient := newMigratedDatabase(tc)

	return &WhenDeletingAccessGrantByIdTestingSuite{
		dbName:                   dbName,
		dbClient:                 dbClient,
		databaseContainerBuilder: databaseContainerBuilder,
		sut:                      repositories.NewAccessGrantRepository(dbClient),
	}
}

func WhenDeletingAccessGrantByIdAfterEach(suite *WhenDeletingAccessGrantByIdTestingSuite) {
	_ = suite.dbClient.Close()
	suite.databaseContainerBuilder.DropDatabase(suite.dbName)
}

func TestWhenDeletingAccessGrantById(t *testing.T) {
	t.Parallel()

	for _, tc := range common_tests.DatabaseTestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			t.Run("Given two grants", func(t *testing.T) {
				t.Parallel()

				t.Run("Should delete the requested grant and keep the other", func(t *testing.T) {
					t.Parallel()
					suite := WhenDeletingAccessGrantByIdBeforeEach(tc)
					defer WhenDeletingAccessGrantByIdAfterEach(suite)

					ctx := context.Background()
					agentId := uuid.New()
					seeds.SeedAgent(suite.dbClient, agentId)
					deleted, err := suite.sut.Create(
						ctx,
						model_builders.NewAccessGrantBuilder().WithAgentId(agentId).Build(),
					)
					assert.NoError(t, err)
					kept, err := suite.sut.Create(
						ctx,
						model_builders.NewAccessGrantBuilder().WithAgentId(agentId).Build(),
					)
					assert.NoError(t, err)

					assert.NoError(t, suite.sut.DeleteById(ctx, deleted.Id))

					grants, err := suite.sut.List(ctx)
					assert.NoError(t, err)
					assert.Len(t, grants, 1)
					assert.Equal(t, kept.Id, grants[0].Id)
				})
			})
		})
	}
}
