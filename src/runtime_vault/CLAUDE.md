# Vault adapter

- **Secrets never touch the DB or config rows** — `runtime_vault` (HashiCorp Vault, KV v1) holds LLM api keys, the agent wallet credentials, and MCP header-auth values. Rows store only the _key/header names_.
