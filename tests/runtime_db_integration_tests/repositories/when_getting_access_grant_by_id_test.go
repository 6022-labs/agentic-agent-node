package repositories_test

import (
	"context"
	"testing"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/runtime_db"
	"github.com/6022-labs/agentic-agent-node/src/runtime_db/repositories"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/container_builders"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/model_builders"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/seeds"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

type WhenGettingAccessGrantByIdTestingSuite struct {
	dbName                   string
	dbClient                 *runtime_db.DatabaseClient
	databaseContainerBuilder container_builders.DatabaseContainerBuilderInterface
	sut                      *repositories.AccessGrantRepository
}

func WhenGettingAccessGrantByIdBeforeEach(tc *common_tests.DatabaseTestCase) *WhenGettingAccessGrantByIdTestingSuite {
	databaseContainerBuilder, dbName, dbClient := newMigratedDatabase(tc)

	return &WhenGettingAccessGrantByIdTestingSuite{
		dbName:                   dbName,
		dbClient:                 dbClient,
		databaseContainerBuilder: databaseContainerBuilder,
		sut:                      repositories.NewAccessGrantRepository(dbClient),
	}
}

func WhenGettingAccessGrantByIdAfterEach(suite *WhenGettingAccessGrantByIdTestingSuite) {
	_ = suite.dbClient.Close()
	suite.databaseContainerBuilder.DropDatabase(suite.dbName)
}

func TestWhenGettingAccessGrantById(t *testing.T) {
	t.Parallel()

	for _, tc := range common_tests.DatabaseTestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			t.Run("Given the grant does not exist", func(t *testing.T) {
				t.Parallel()

				t.Run("Should return nil without error", func(t *testing.T) {
					t.Parallel()
					suite := WhenGettingAccessGrantByIdBeforeEach(tc)
					defer WhenGettingAccessGrantByIdAfterEach(suite)

					got, err := suite.sut.GetById(context.Background(), uuid.New())
					assert.NoError(t, err)
					assert.Nil(t, got)
				})
			})

			t.Run("Given an API key that expires", func(t *testing.T) {
				t.Parallel()

				t.Run("Should return the persisted row", func(t *testing.T) {
					t.Parallel()
					suite := WhenGettingAccessGrantByIdBeforeEach(tc)
					defer WhenGettingAccessGrantByIdAfterEach(suite)

					ctx := context.Background()
					agentId := uuid.New()
					seeds.SeedAgent(suite.dbClient, agentId)
					expiresAt := time.Now().Add(time.Hour).UTC().Truncate(time.Second)
					created, err := suite.sut.Create(
						ctx,
						model_builders.NewAccessGrantBuilder().
							WithAgentId(agentId).
							WithApiKey("hash").
							WithExpiresAt(expiresAt).
							Build(),
					)
					assert.NoError(t, err)

					got, err := suite.sut.GetById(ctx, created.Id)
					assert.NoError(t, err)
					assert.Nil(t, got.Address)
					assert.True(t, expiresAt.Equal(*got.ExpiresAt))
				})
			})
		})
	}
}
