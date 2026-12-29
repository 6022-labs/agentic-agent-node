# Background jobs

## Jobs

- `agent_job` keeps one `jobs` table for every kind of background work.
- Other modules create, read, list and cancel jobs only through its use cases (`CreateJob`, `GetJob`, `ListJobs`, `CancelJob`), never its repository.
- A kind is added by an `agent_job_<domain>` adapter providing a `JobHandlerInterface` into the `job_handlers` dig group; `JobProcessorDaemon` on every runtime replica claims the kinds it has a handler for, leased for `job_processing.lease_duration_seconds` the way agentic-orchestrator's broker leases participants (`conversation_processor_daemon.go`).
- An idle daemon multiplies its polling interval by 4 from one second up to `job_processing.max_tick_interval_seconds` (default 900: polling more often keeps a Railway service from sleeping), and `CreateJob` wakes its own replica through `JobAnnouncerInterface`; another replica, or a crashed one's expired lease, waits for the next poll.
- `JobProcessor` runs each claimed job and stores its outcome.
- A crashed replica's job is claimed again when its lease expires, up to `job_processing.max_attempts` claims, so a handler must be safe to rerun.
- `FinishedJobPurgeDaemon` runs `FinishedJobPurger`, which deletes jobs finished more than `job_processing.retention_hours` ago.

## A2A tasks

- **A2A tasks**: `contextId` is the conversation and `messageId` the idempotency key.
- `agent_reasoning` never imports `agent_job`: it keeps `A2ATask` behind `A2ATaskResolverInterface` (`OwnerId` the caller who submitted it, `ConversationId` its conversation), and each adapter serves one domain: `agent_reasoning_job` implements it as `A2ATaskResolver` on `agent_job`'s use cases, storing each task as an `a2a_task` job (input and result as the job's JSON), and `agent_job_reasoning` runs those jobs with `A2ATaskJobHandler`, which calls `HandleA2ATask`.
- Another task kind adds its own resolver and handler beside them.
- `HandleA2AMessage` creates a task for a `SendMessage` with `configuration.returnImmediately`: it claims or resumes the conversation (an empty `contextId` starts one under a random id) and creates the task once under an id derived from the caller and `messageId`, so a resubmission returns the same `Task` and serves no turn (`turnServed: false`, so the gateway frees its nonce).
- `GetTask`, `ListTasks` and `CancelTask` serve only the caller's own tasks.
- A paid task keeps its verified payment in its input and answers without a receipt, so the gateway keeps the nonce claimed; `HandleA2ATask` drives it as its owner: the `ResponseDriver` turn ends by the payment's settle-by time and settles once done, and `JobProcessor` stores the result: a failed or canceled task is never charged, a rerun never settles twice, and a failed settlement fails the task with its answer withheld.
- Receipts follow a2a-x402: `x402.payment.status` and the `x402.payment.receipts` list in the final status message's `metadata`.
