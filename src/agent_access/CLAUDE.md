# Access: who may see and configure the agent

`agent_access` is the only source of authorization for configuration; `/responses` and `/a2a` follow the payment rules alone. One `access_grants` row per wallet or API key (`kind`) holds its `role` (`owner` and `agent` are kept by the node, everything granted is a `member`) and its permissions: each `common/access` scope (`identity`, `llm`, `tools`, `memory`, `payments`, `access`) is absent, `read` or `write` (write includes read).

- **System rows**: the `owner` and `agent` wallets always have every permission, new scopes included, and refuse edits (409 `system_grant`). `RegistrationReconciler` and the wallet bootstrap keep them current through `AccessSynchronizerInterface`; the owner is only re-read from the chain by the sync `AgentResolver.Get` starts, so a transfer moves the owner row at the next sync, and nothing else.
- **Before mint** there is no owner row: any wallet signs in with every permission, but creating a grant is refused (409 `agent_not_minted`), or it would outlive the claim.
- **Every gateway request** resolves its caller in `AuthenticationMiddleware` (`AuthenticateCaller` → runtime `GetCallerAccess`), so a change applies at once; a wallet without a grant gets 401 `not_authorized`.
- **Expiry** (`expiresAt`, optional, on wallets and API keys, never on system rows) is fixed at creation: once past, the caller gets 401 `access_expired` and the grant can only be removed.
- **Each gateway configuration use case starts with `RequirePermission(ctx, scope, level)`** (403 `permission_denied`), so HTTP and MCP follow one rule; a new use case adds its own and a "Given the caller lacks the permission" test. An action that sends a stored secret needs `write`.
- **API keys** are shown once and stored as a SHA-256 hash. They have no wallet, so they never pay.
- `access: write` can grant everything, itself included, and `tools: write` is close to full control (`run_command` reaches the loopback runtime); the console warns about both.
- The console reads `GET /access/me` (`useAccess().can`) to hide pages and controls; that is display only, the gateway decides.
