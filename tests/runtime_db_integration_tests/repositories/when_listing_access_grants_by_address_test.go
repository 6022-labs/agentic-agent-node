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

type WhenListingAccessGrantsByAddressTestingSuite struct {
	dbName                   string
	dbClient                 *runtime_db.DatabaseClient
	databaseContainerBuilder container_builders.DatabaseContainerBuilderInterface
	sut                      *repositories.AccessGrantRepository
}

func WhenListingAccessGrantsByAddressBeforeEach(
	tc *common_tests.DatabaseTestCase,
) *WhenListingAccessGrantsByAddressTestingSuite {
	databaseContainerBuilder, dbName, dbClient := newMigratedDatabase(tc)

	return &WhenListingAccessGrantsByAddressTestingSuite{
		dbName:                   dbName,
		dbClient:                 dbClient,
		databaseContainerBuilder: databaseContainerBuilder,
		sut:                      repositories.NewAccessGrantRepository(dbClient),
	}
}

func WhenListingAccessGrantsByAddressAfterEach(suite *WhenListingAccessGrantsByAddressTestingSuite) {
	_ = suite.dbClient.Close()
	suite.databaseContainerBuilder.DropDatabase(suite.dbName)
}

func TestWhenListingAccessGrantsByAddress(t *testing.T) {
	t.Parallel()

	for _, tc := range common_tests.DatabaseTestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			t.Run("Given grants of several addresses", func(t *testing.T) {
				t.Parallel()

				t.Run("Should return only that address's", func(t *testing.T) {
					t.Parallel()
					suite := WhenListingAccessGrantsByAddressBeforeEach(tc)
					defer WhenListingAccessGrantsByAddressAfterEach(suite)

					ctx := context.Background()
					agentId := uuid.New()
					seeds.SeedAgent(suite.dbClient, agentId)
					created, err := suite.sut.Create(
						ctx,
						model_builders.NewAccessGrantBuilder().WithAgentId(agentId).Build(),
					)
					assert.NoError(t, err)
					_, err = suite.sut.Create(ctx, model_builders.NewAccessGrantBuilder().WithAgentId(agentId).Build())
					assert.NoError(t, err)
					_, err = suite.sut.Create(
						ctx,
						model_builders.NewAccessGrantBuilder().WithAgentId(agentId).WithApiKey("hash").Build(),
					)
					assert.NoError(t, err)

					grants, err := suite.sut.ListByAddress(ctx, *created.Address)
					assert.NoError(t, err)
					assert.Len(t, grants, 1)
					assert.Equal(t, created.Id, grants[0].Id)
				})
			})
		})
	}
}
