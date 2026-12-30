package seeds

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/models"
	"github.com/6022-labs/agentic-agent-node/src/runtime_db"
)

// SeedSelfTool inserts a self_tools row directly.
func SeedSelfTool(dbClient *runtime_db.DatabaseClient, tool *models.SelfTool) *models.SelfTool {
	if err := dbClient.GetDB(context.Background()).Create(tool).Error; err != nil {
		panic(err)
	}
	return tool
}
