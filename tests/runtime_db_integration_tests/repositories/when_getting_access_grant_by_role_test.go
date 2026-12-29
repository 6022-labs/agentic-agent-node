package repositories_test

import (
	"context"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_access/models/enums"
	runtime_common_repositories "github.com/6022-labs/agentic-agent-node/src/runtime_common/repositories"
	"github.com/6022-labs/agentic-agent-node/src/runtime_db"
	"github.com/6022-labs/agentic-agent-node/src/runtime_db/repositories"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/container_builders"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/model_builders"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/seeds"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

type WhenGettingAccessGrantByRoleTestingSuite struct {
	dbName                   string
	dbClient                 *runtime_db.DatabaseClient
	databaseContainerBuilder container_builders.DatabaseContainerBuilderInterface
	sut                      *repositories.AccessGrantRepository
}

func WhenGettingAccessGrantByRoleBeforeEach(
	tc *common_tests.DatabaseTestCase,
) *WhenGettingAccessGrantByRoleTestingSuite {
	databaseContainerBuilder, dbName, dbClient := newMigratedDatabase(tc)

	return &WhenGettingAccessGrantByRoleTestingSuite{
		dbName:                   dbName,
		dbClient:                 dbClient,
		databaseContainerBuilder: databaseContainerBuilder,
		sut:                      repositories.NewAccessGrantRepository(dbClient),
	}
}

func WhenGettingAccessGrantByRoleAfterEach(suite *WhenGettingAccessGrantByRoleTestingSuite) {
	_ = suite.dbClient.Close()
	suite.databaseContainerBuilder.DropDatabase(suite.dbName)
}

func TestWhenGettingAccessGrantByRole(t *testing.T) {
	t.Parallel()

	for _, tc := range common_tests.DatabaseTestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			t.Run("Given the grant does not exist", func(t *testing.T) {
				t.Parallel()

				t.Run("Should return nil without error", func(t *testing.T) {
					t.Parallel()
					suite := WhenGettingAccessGrantByRoleBeforeEach(tc)
					defer WhenGettingAccessGrantByRoleAfterEach(suite)

					got, err := suite.sut.GetByRole(context.Background(), enums.AccessGrantRoleOwner)
					assert.NoError(t, err)
					assert.Nil(t, got)
				})
			})

			t.Run("Given an owner grant and a wallet", func(t *testing.T) {
				t.Parallel()

				t.Run("Should return the owner grant when locking", func(t *testing.T) {
					t.Parallel()
					suite := WhenGettingAccessGrantByRoleBeforeEach(tc)
					defer WhenGettingAccessGrantByRoleAfterEach(suite)

					ctx := context.Background()
					agentId := uuid.New()
					seeds.SeedAgent(suite.dbClient, agentId)
					_, err := suite.sut.Create(ctx, model_builders.NewAccessGrantBuilder().WithAgentId(agentId).Build())
					assert.NoError(t, err)
					owner, err := suite.sut.Create(
						ctx,
						model_builders.NewAccessGrantBuilder().
							WithAgentId(agentId).
							WithRole(enums.AccessGrantRoleOwner).
							Build(),
					)
					assert.NoError(t, err)

					scopedCtx, transaction, err := suite.dbClient.BeginTransaction(ctx)
					assert.NoError(t, err)
					defer func() { _ = transaction.Rollback() }()
					got, err := suite.sut.GetByRole(
						scopedCtx,
						enums.AccessGrantRoleOwner,
						runtime_common_repositories.ToLock,
					)
					assert.NoError(t, err)
					assert.Equal(t, owner.Id, got.Id)
				})
			})
		})
	}
}
