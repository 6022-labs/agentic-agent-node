package configurations

import (
	"context"

	agent_identity_services "github.com/6022-labs/agentic-agent-node/src/agent_identity/services"
	agent_reasoning_services "github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services"
	"github.com/gofiber/fiber/v3"
	"go.uber.org/dig"
	"go.uber.org/zap"
)

// ConfigureBootstrap readies the runtime before it serves.
func ConfigureBootstrap(container *dig.Container) {
	err := container.Invoke(func(
		app *fiber.App,
		bootstrapRunner *agent_identity_services.BootstrapRunner,
		selfToolReconciler *agent_reasoning_services.SelfToolReconciler,
		logger *zap.Logger,
	) error {
		// Stops the ENS refresh the bootstrap leaves running.
		bootstrapCtx, cancelBootstrap := context.WithCancel(context.Background())
		app.Hooks().OnPreShutdown(func() error {
			cancelBootstrap()
			return nil
		})

		// Runtime owns wallet bootstrap. Vault-backed wallet generation is fast, so
		// this runs synchronously before the server starts serving.
		if err := bootstrapRunner.Run(bootstrapCtx); err != nil {
			logger.Error("bootstrap runner failed", zap.Error(err))
			return err
		}

		// Self tool rows must mirror the registry before the first inference turn.
		if err := selfToolReconciler.Reconcile(bootstrapCtx); err != nil {
			logger.Error("self tool reconciliation failed", zap.Error(err))
			return err
		}
		return nil
	})
	if err != nil {
		panic(err)
	}
}
