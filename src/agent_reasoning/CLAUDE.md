# Reasoning

A2A tasks: `src/agent_job/CLAUDE.md`. Payments: `src/agent_payment/CLAUDE.md`.

## Inbound protocols, each over one turn

- The runtime owns every protocol a caller speaks to the agent; the gateway only authenticates, gates payment and relays (`/responses` → `/internal/responses`, `/a2a` → `/internal/a2a`).
- `ResponseDriver` (`ResponseDriverInterface`) is the protocol-neutral turn on `ResponseTurn` / `ResponseTurnResult`: conversation-key limit, caller session, deduped history, inference loop, persistence, payment settlement, metrics, trace.
- One turn at a time per conversation: `ConversationTurnGuard` (`agent_knowledge`) leases the conversation row like a job (`conversation.lease_duration_seconds`) until the turn settles; a parallel turn gets 409 `conversation_busy` before settling, so the gateway frees its nonce.
- What the agent brings to every turn (agent, LLM connection, guidance, self tools, MCP tools) comes from `AgentContextLoader`.
- Each protocol is its request's `ToTurn()`, its response's `FromTurn(request, result)` and a use case over the shared `ResponseDriver`: `CreateResponseRequest` / `CreateResponseResponse` for `CreateResponse`, `HandleA2AMessageRequest` / `HandleA2AMessageResponse` for `HandleA2AMessage`, which also dispatches the JSON-RPC methods that run no turn.
- The mapping is pure, so it has no port.
- A new protocol adds a request, a response, a use case and a controller; it never touches the driver.
- A2A wire types (`Request`, `Message`, `Part`, methods, error codes) live once in `common/a2a`, shared with the outbound `agent_reasoning_http_a2a`.

## Outbound calls

- `call_agent` answers a peer's challenge on its own (`Eip191SignerInterface`) when the model passed no payment signature and the challenge's domain and URI origin match the endpoint called; EIP-1271/6492 smart wallets and Solana are out of scope.
