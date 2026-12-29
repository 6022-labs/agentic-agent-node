package repositories_test

import (
	"context"
	"testing"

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

type WhenCreatingAccessGrantTestingSuite struct {
	dbName                   string
	dbClient                 *runtime_db.DatabaseClient
	databaseContainerBuilder container_builders.DatabaseContainerBuilderInterface
	sut                      *repositories.AccessGrantRepository
}

func WhenCreatingAccessGrantBeforeEach(tc *common_tests.DatabaseTestCase) *WhenCreatingAccessGrantTestingSuite {
	databaseContainerBuilder, dbName, dbClient := newMigratedDatabase(tc)

	return &WhenCreatingAccessGrantTestingSuite{
		dbName:                   dbName,
		dbClient:                 dbClient,
		databaseContainerBuilder: databaseContainerBuilder,
		sut:                      repositories.NewAccessGrantRepository(dbClient),
	}
}

func WhenCreatingAccessGrantAfterEach(suite *WhenCreatingAccessGrantTestingSuite) {
	_ = suite.dbClient.Close()
	suite.databaseContainerBuilder.DropDatabase(suite.dbName)
}

func TestWhenCreatingAccessGrant(t *testing.T) {
	t.Parallel()

	for _, tc := range common_tests.DatabaseTestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			t.Run("Given a wallet", func(t *testing.T) {
				t.Parallel()

				t.Run("Should persist its permissions", func(t *testing.T) {
					t.Parallel()
					suite := WhenCreatingAccessGrantBeforeEach(tc)
					defer WhenCreatingAccessGrantAfterEach(suite)

					ctx := context.Background()
					agentId := uuid.New()
					seeds.SeedAgent(suite.dbClient, agentId)
					created, err := suite.sut.Create(
						ctx,
						model_builders.NewAccessGrantBuilder().
							WithAgentId(agentId).
							WithPermissions(access.Permissions{access.ScopeLlm: access.LevelWrite}).
							Build(),
					)
					assert.NoError(t, err)

					got, err := suite.sut.GetById(ctx, created.Id)
					assert.NoError(t, err)
					assert.Equal(t, *created.Address, *got.Address)
					assert.Equal(t, access.Permissions{access.ScopeLlm: access.LevelWrite}, got.Permissions)
				})
			})

			t.Run("Given two API keys", func(t *testing.T) {
				t.Parallel()

				t.Run("Should persist both, neither having an address", func(t *testing.T) {
					t.Parallel()
					suite := WhenCreatingAccessGrantBeforeEach(tc)
					defer WhenCreatingAccessGrantAfterEach(suite)

					ctx := context.Background()
					agentId := uuid.New()
					seeds.SeedAgent(suite.dbClient, agentId)
					_, err := suite.sut.Create(
						ctx,
						model_builders.NewAccessGrantBuilder().WithAgentId(agentId).WithApiKey("hash-1").Build(),
					)
					assert.NoError(t, err)
					_, err = suite.sut.Create(
						ctx,
						model_builders.NewAccessGrantBuilder().WithAgentId(agentId).WithApiKey("hash-2").Build(),
					)
					assert.NoError(t, err)

					grants, err := suite.sut.List(ctx)
					assert.NoError(t, err)
					assert.Len(t, grants, 2)
				})
			})

			t.Run("Given an API key hash that already exists", func(t *testing.T) {
				t.Parallel()

				t.Run("Should fail with a unique violation", func(t *testing.T) {
					t.Parallel()
					suite := WhenCreatingAccessGrantBeforeEach(tc)
					defer WhenCreatingAccessGrantAfterEach(suite)

					ctx := context.Background()
					agentId := uuid.New()
					seeds.SeedAgent(suite.dbClient, agentId)
					_, err := suite.sut.Create(
						ctx,
						model_builders.NewAccessGrantBuilder().WithAgentId(agentId).WithApiKey("hash").Build(),
					)
					assert.NoError(t, err)

					_, err = suite.sut.Create(
						ctx,
						model_builders.NewAccessGrantBuilder().WithAgentId(agentId).WithApiKey("hash").Build(),
					)
					assertUniqueViolation(t, err)
				})
			})

			t.Run("Given a wallet that already has a grant with that role", func(t *testing.T) {
				t.Parallel()

				t.Run("Should fail with a unique violation", func(t *testing.T) {
					t.Parallel()
					suite := WhenCreatingAccessGrantBeforeEach(tc)
					defer WhenCreatingAccessGrantAfterEach(suite)

					ctx := context.Background()
					agentId := uuid.New()
					seeds.SeedAgent(suite.dbClient, agentId)
					created, err := suite.sut.Create(
						ctx,
						model_builders.NewAccessGrantBuilder().WithAgentId(agentId).Build(),
					)
					assert.NoError(t, err)

					_, err = suite.sut.Create(
						ctx,
						model_builders.NewAccessGrantBuilder().
							WithAgentId(agentId).
							WithAddress(*created.Address).
							Build(),
					)
					assertUniqueViolation(t, err)
				})
			})
		})
	}
}
