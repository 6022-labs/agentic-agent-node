package repositories_test

import (
	"context"
	"testing"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/common/access"
	"github.com/6022-labs/agentic-agent-node/src/runtime_db"
	"github.com/6022-labs/agentic-agent-node/src/runtime_db/repositories"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/container_builders"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/model_builders"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/seeds"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

type WhenUpdatingAccessGrantTestingSuite struct {
	dbName                   string
	dbClient                 *runtime_db.DatabaseClient
	databaseContainerBuilder container_builders.DatabaseContainerBuilderInterface
	sut                      *repositories.AccessGrantRepository
}

func WhenUpdatingAccessGrantBeforeEach(tc *common_tests.DatabaseTestCase) *WhenUpdatingAccessGrantTestingSuite {
	databaseContainerBuilder, dbName, dbClient := newMigratedDatabase(tc)

	return &WhenUpdatingAccessGrantTestingSuite{
		dbName:                   dbName,
		dbClient:                 dbClient,
		databaseContainerBuilder: databaseContainerBuilder,
		sut:                      repositories.NewAccessGrantRepository(dbClient),
	}
}

func WhenUpdatingAccessGrantAfterEach(suite *WhenUpdatingAccessGrantTestingSuite) {
	_ = suite.dbClient.Close()
	suite.databaseContainerBuilder.DropDatabase(suite.dbName)
}

func TestWhenUpdatingAccessGrant(t *testing.T) {
	t.Parallel()

	for _, tc := range common_tests.DatabaseTestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			t.Run("Given a grant exists", func(t *testing.T) {
				t.Parallel()

				t.Run("Should persist its new name, permissions and expiry", func(t *testing.T) {
					t.Parallel()
					suite := WhenUpdatingAccessGrantBeforeEach(tc)
					defer WhenUpdatingAccessGrantAfterEach(suite)

					ctx := context.Background()
					agentId := uuid.New()
					seeds.SeedAgent(suite.dbClient, agentId)
					grant, err := suite.sut.Create(
						ctx,
						model_builders.NewAccessGrantBuilder().
							WithAgentId(agentId).
							WithApiKey("hash").
							WithExpiresAt(time.Now().Add(time.Hour)).
							Build(),
					)
					assert.NoError(t, err)
					grant.Name = "Renamed"
					grant.ExpiresAt = nil
					grant.Permissions = access.Permissions{access.ScopeTools: access.LevelRead}

					_, err = suite.sut.Update(ctx, grant)
					assert.NoError(t, err)

					got, err := suite.sut.GetById(ctx, grant.Id)
					assert.NoError(t, err)
					assert.Equal(t, "Renamed", got.Name)
					assert.Nil(t, got.ExpiresAt)
					assert.Equal(t, access.Permissions{access.ScopeTools: access.LevelRead}, got.Permissions)
				})
			})
		})
	}
}
