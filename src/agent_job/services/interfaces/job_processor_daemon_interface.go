package interfaces

import "context"

// JobProcessorDaemonInterface runs due jobs in the background for as long as the process lives.
type JobProcessorDaemonInterface interface {
	// Start does nothing without a handler or once started.
	Start(ctx context.Context)
	// Stop requeues the running jobs and waits for them to return.
	Stop()
}
