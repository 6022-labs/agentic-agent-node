# A2A caller identity for MCP

This opt-in extension lets a trusted HTTP MCP server identify the wallet of the authenticated A2A turn. The node signs the request on behalf of the caller. The signature does not prove user consent to a tool action. Enforce permissions separately.

## Operator setup

Require wallet authentication and restrict internal caller headers to the authenticated gateway. Do not enable this if arbitrary commands or model tools can read runtime secrets. Isolate those tools from the runtime OS account and secret mount.

Set `MCP_CALLER_POLICIES_FILE` to a private regular file (0400 or 0600, at most 1 MiB) at startup. Replace the placeholders below with the existing MCP connection UUID and an independent Ed25519 seed per destination and environment.

```json
[{
  "connectionId": "<connection UUID>",
  "url": "https://tools.example/mcp",
  "forwardCallerIdentity": true,
  "seedHex": "<64 hexadecimal characters>"
}]
```

Pin the corresponding raw public key at the receiver. Keep the seed out of prompts, MCP settings, source control and logs. Redact authorization and attestation headers, which can identify users. Unset the file variable and restart to disable. No schema migration is needed.

Only enabled IDs in immediate or queued A2A turns sign calls. The exact HTTPS URL must include a path and exclude credentials, query and fragment. Redirects are disabled for these exchanges. Discovery and initialization carry no proof. The transport reserves and strips any supplied `X-6022-Caller-Attestation`. Signed requests require a nonzero lowercase EVM address, a single Authorization value and one JSON-RPC tools/call POST (up to 1 MiB).

## Receiver contract

Authenticate the token and check its scope. Require exactly one `X-6022-Caller-Attestation` with value `wallet.unixSeconds.nonceHex.signatureHex`. Use decimal seconds and lowercase hex (16 random nonce bytes, 64 signature bytes). Verify Ed25519 over these UTF-8 lines joined with LF, without a final LF.

```text
6022 A2A v1
POST <configured absolute HTTPS URL>
<wallet>.<unixSeconds>.<nonceHex>
<lowercase SHA-256 hex of the exact Authorization value>
<lowercase SHA-256 hex of the exact body bytes>
```

Pin the URL independently of request headers. Reject timestamps outside ±60 seconds and atomically consume each verified nonce through timestamp + 60 seconds across all workers. Never accept an unsigned wallet from tool arguments as a fallback.

## Local tests

```sh
go test ./tests/agent_reasoning_http_mcp_unit_tests/... ./tests/agent_reasoning_unit_tests/use_cases
go test ./tests/agent_reasoning_http_mcp_integration_tests/clients ./tests/agent_reasoning_http_mcp_integration_tests/transports
```
