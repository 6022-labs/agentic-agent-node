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

type WhenListingAccessGrantsTestingSuite struct {
	dbName                   string
	dbClient                 *runtime_db.DatabaseClient
	databaseContainerBuilder container_builders.DatabaseContainerBuilderInterface
	sut                      *repositories.AccessGrantRepository
}

func WhenListingAccessGrantsBeforeEach(tc *common_tests.DatabaseTestCase) *WhenListingAccessGrantsTestingSuite {
	databaseContainerBuilder, dbName, dbClient := newMigratedDatabase(tc)

	return &WhenListingAccessGrantsTestingSuite{
		dbName:                   dbName,
		dbClient:                 dbClient,
		databaseContainerBuilder: databaseContainerBuilder,
		sut:                      repositories.NewAccessGrantRepository(dbClient),
	}
}

func WhenListingAccessGrantsAfterEach(suite *WhenListingAccessGrantsTestingSuite) {
	_ = suite.dbClient.Close()
	suite.databaseContainerBuilder.DropDatabase(suite.dbName)
}

func TestWhenListingAccessGrants(t *testing.T) {
	t.Parallel()

	for _, tc := range common_tests.DatabaseTestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			t.Run("Given no grant exists", func(t *testing.T) {
				t.Parallel()

				t.Run("Should return an empty list", func(t *testing.T) {
					t.Parallel()
					suite := WhenListingAccessGrantsBeforeEach(tc)
					defer WhenListingAccessGrantsAfterEach(suite)

					grants, err := suite.sut.List(context.Background())
					assert.NoError(t, err)
					assert.Empty(t, grants)
				})
			})

			t.Run("Given two grants", func(t *testing.T) {
				t.Parallel()

				t.Run("Should return the oldest first", func(t *testing.T) {
					t.Parallel()
					suite := WhenListingAccessGrantsBeforeEach(tc)
					defer WhenListingAccessGrantsAfterEach(suite)

					ctx := context.Background()
					agentId := uuid.New()
					seeds.SeedAgent(suite.dbClient, agentId)
					newer, err := suite.sut.Create(
						ctx,
						model_builders.NewAccessGrantBuilder().WithAgentId(agentId).WithCreatedAt(time.Now()).Build(),
					)
					assert.NoError(t, err)
					older, err := suite.sut.Create(
						ctx,
						model_builders.NewAccessGrantBuilder().
							WithAgentId(agentId).
							WithCreatedAt(time.Now().Add(-time.Hour)).
							Build(),
					)
					assert.NoError(t, err)

					grants, err := suite.sut.List(ctx)
					assert.NoError(t, err)
					assert.Len(t, grants, 2)
					assert.Equal(t, older.Id, grants[0].Id)
					assert.Equal(t, newer.Id, grants[1].Id)
				})
			})
		})
	}
}
