# MCP access to the gateway

- `gateway_mcp` is an inbound adapter like `gateway_mvc`, serving `/mcp` (public at `/api/mcp`) in the authenticated group: one `*_tool.go` per gateway use case, except the four `/auth/*` ones, `AuthenticateCaller`, `AuthorizeCallerAccess`, the ones that call the agent (`CreateResponse`, `SendA2AMessage`: MCP configures the agent, it never talks to it) and the ones that only serve the console (`GetReadiness`, `ValidateLlmConfig`, `GetAgentMintInfo`, `GetAgentEnsInfo`).
- Any other new gateway use case gets its tool in the same change.
- `ToolResultWriter` answers use case errors with the HTTP API's bodies.
- `McpController` refuses JSON-RPC batches, which the rate limiter would count as one request.
- A tool that can send a stored secret to a caller-given url is never marked read-only.
