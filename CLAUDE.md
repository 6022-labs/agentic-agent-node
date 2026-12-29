# agentic-agent-node

The 6022 agent runtime: a gateway, a runtime and a web console for one agent.

<!-- Shared rules: same text in every repo. Change it everywhere or nowhere; exceptions go under "This repo". -->

## Code style

- **Comments**: one line, only the non-obvious: a why, an invariant, a contract between packages. Two lines at most on an interface or its methods. Start with the identifier name. Doc comments sit on the port: the implementation keeps its type comment and those on private helpers, its methods carry none. Your first draft has too many: cut it.
- **Names**: a dependency takes its full type name, without the package or `Interface`: `EnsPublisherInterface` is `ensPublisher`, `*settings.AgentIdentitySettings` is `agentIdentitySettings`. `logger`, `client`, `ctx` and local domain values (`agent`, `tokenId`) stay short. Name a port after the domain concept, not the mechanism.
- **Helpers**: a private helper is a method on the type that uses it, not a package-level `func`. Only exceptions: `New...`, `Add<Module>Configuration` and its `provide...` helpers, enum and lookup helpers, `helpers/` and `utils/` packages, the API of a deliberate utility package. A package-level `var` is only for an immutable value a `const` cannot express.
- **Lines** stay under 120 characters (`make fmt`). Shorten a long comment, never wrap it.

## Boundaries

Hexagonal: a domain package holds `configurations/ services/ services/interfaces/ repositories/ models/ settings/ use_cases/`; adapters are sibling packages implementing its ports.

- **Domain logic lives in the domain package only.** Adapters translate, nothing else.
- **Inbound adapters are transport only** (controllers, listeners, consumers, MCP tools): decode, call exactly one use case, map the result. No business logic and no validation rule: those live in the use case.
- **Use cases are the entry points**: they return `(*response, error)` or `error`, depend only on ports, and know no framework type.
- **One owner per tier-service.** A dependency that does I/O, reaches an external system or is cross-cutting infrastructure has one owner package and a port; nothing else imports its library. An import found elsewhere is a leak: fix it, don't spread it. Pure code is not a boundary: `samber/lo`, stdlib, go-ethereum value types, generated contract bindings, `abi` encoding and `crypto` math.
- **OpenTelemetry** is imported only by a module's `metrics/` and `traces/` packages and the telemetry bootstrap. Others use the `interfaces/` port. A new metric is a method on that type and its interface. Constructors fall back to a noop meter.
- **Domains never import each other**, nor a `*_host`. Bridge adapter `<a>_<b>` is called by `a` only and enters `b` through its use cases, never its repositories or service ports; `b` calling `a` is a separate `<b>_<a>`. Adapters keep port implementations in `services/`, conversions in `mappers/`.
- **Shared infrastructure stays generic**: per-case behavior is a strategy in a dig group, not a branch.
- **Types**: `models/` holds persisted entities and their enums. Another port type lives in its port's `*_interface.go`, and tests build it as a literal. Use case requests and responses own their fields, never a model or port struct; convert only in `To...` and `From...`.
- **New behavior**: define or extend the port, write the domain logic, implement the port in its adapter, wire it in `configurations/`. For a feature across domains, get that layout approved before coding.

## Tests

- **Every new behavior ships with its test in the same change.** Apply these rules to every test file you touch, without asking.
- **Unit tests** (`tests/<package>_unit_tests/`) start no server and mock every port, metrics and traces included. **Integration tests** (`tests/<package>_integration_tests/`) run against a real server (Postgres, Vault, Redis, anvil) through `container_builders`, which needs Docker, or an `httptest` server. They stay out of the unit run.
- **HTTP adapters**: only a client or transport is tested against `httptest`, as an integration test. Everything else, a service included, mocks the client.
- **Blockchain adapters**: a test that reaches a chain is an integration test on anvil, with contracts deployed from Solidity fixtures, never a fake JSON-RPC server. A case anvil cannot produce stays untested.
- **Structure**: `when_<behavior>_test.go`, one file and one suite per public method, nested `Given...` (conditions) and `Should...` (one outcome, no condition in the title). Givens follow the code: validation, dependencies in call order, success last. Build the request at Given level, expectations in a per-Given `initSuite`. gomock, testify, `model_builders`.
- **`BeforeEach` only builds the suite**: it captures nothing. A case that checks a call asserts it with its own expectation.
- **One `t.Run` per case**: no table-driven cases, loops or concatenated titles, no duplicate Given.
- **Test behavior where it lives, once.** Don't add controller, body-binding, `configurations/` or data-migration tests; existing ones stay. Validation rules only in the request's test; the use case keeps one invalid-request Given.
- **Assert the outcome the title names** (error type and code, or the field), never a bare `assert.Error`.
- **One wording per situation**: reuse the titles existing tests use for the same case. Similar flows (a use case and the client it calls, sibling operations) use the same Givens in the same order.
- **Valid Ethereum addresses are random** (`common_tests.RandomEthAddress()` where it exists); only invalid ones stay literal.
- **Mocks are generated, never hand-written**, into `tests/<domain>_mocks/`. Run `make mocks` after any interface change ([`deepsearch-mockgen-cli`](https://github.com/FournyP/deepsearch-mockgen-cli)).

## Cross-cutting

- **DI**: `go.uber.org/dig`. Each module exposes `Add<Module>Configuration(container)`, wired in the host's `configurations/di_configuration.go`. `configurations/` is wiring only: logic found there moves to `helpers/` or `services/`, with its test.
- **Config**: `koanf`. Every setting works from both `appsettings*.json` and env (`JWT__SIGNING_KEY` is `jwt.signing_key`). A new one has a tag, a default in the `New...` constructor, its unit in its name (`*_seconds`) and a checked env override. The settings a domain reads live in its own `settings/`. Settings structs mirror the JSON tree, one struct per section: `payment.receive` is `PaymentReceiveSettings`. A new key joins its section's struct, never a sibling loaded from a sub-key.
- **Errors**: fail with concrete types from `common/errors`; shared sentinels live there too. They are mapped to a status and logged once, at the boundary: no logger in a use case just to log a returned error. A hidden cause is logged, never sent to the caller. Adapters pass domain errors through unchanged and remap only transport or unexpected failures. Prefer a plain error to a clever fallback.
- **Secrets** a service stores live in Vault; those it is configured with come from the environment. Never in a database row, a committed file or a log.
- **Logging**: `go.uber.org/zap`, injected.
- **One owner per rule**: a validation rule several use case requests share lives in one base request struct they embed and call first. Sibling requests validate the same field the same way.
- **Code lives in the narrowest package that uses it.**
- **Docs match behavior**: Swagger, where the repo has it, declares every header a route reads and every status it returns. Regenerate docs and clients after a change.

## Before handing work back

- [ ] Tests for every new behavior; mocks, docs and clients regenerated.
- [ ] No library imported outside its owner, no logic in an inbound adapter, no import between domains.
- [ ] Comments cut to one line; new settings work from JSON and env.
- [ ] `make fmt`, `make build`, `make lint` and `make test` pass.

<!-- End of shared rules. -->

## This repo

**Package details live in the `CLAUDE.md` of each package**, loaded when you work there. Update it in the same change. Details go there, not here.

Single Go module (`github.com/6022-labs/agentic-agent-node`, Go 1.27), **two binaries** + the web console, all in one image. **One agent = one container** — so the runtime DB holds at most **one** LLM connection row and **one** agent-identity row.

### Rules that always apply

- Never add an externally routable path to the runtime: `runtime_host` trusts loopback only.
- `agent_reasoning` never imports `agent_job`; other modules reach jobs only through `agent_job`'s use cases.
- Both binaries ship together: the access and responses contracts change in lockstep.
- Every gateway configuration use case starts with `RequirePermission(ctx, scope, level)` and has a "Given the caller lacks the permission" test. Details in `src/agent_access/CLAUDE.md`.
- Any metric added, renamed, removed or given new attributes: check `grafana/dashboards/` in the same change and add or update its panel (`access.resolution` is `access_resolution_total` there).
- A new gateway use case gets its MCP tool in the same change (exceptions in `src/gateway_mcp/CLAUDE.md`).
- Vault and RPC calls never run inside a unit of work; every call inside one takes `unitOfWork.Context()`. A read that must hold its rows until the scope ends takes `ToLock` (`runtime_common/repositories`); add it to the read port when a use case needs it.
- A paid turn that fails is never settled, and a payment signature never works twice.
- No `turn` in new names (existing `ResponseTurn*` stay).

### Public exposure: the gateway is the only externally reachable backend

nginx (port **5000** in-container) is the single public listener. **Nothing else is reachable from outside.**

- `/` → web console (SPA from `web/dist`).
- `/api/*` → proxied to **`gateway_host`** on loopback, **`/api` prefix stripped** (gateway routes stay at root).
- `/.well-known/*` → proxied verbatim to `gateway_host` (reserved for the A2A agent card).

- **`gateway_host`** (loopback, behind nginx) — the only backend exposed to end users. Auth (wallet: challenge nonce → EIP-191 `personal_sign` → JWT; or an `ank_` API key), config endpoints, `/responses`, `/a2a`, `/mcp`. `/health` is liveness only; `/ready` answers 200 once the runtime has finished its bootstrap, so a platform waking a sleeping node must wait on `/api/ready` before it releases the held request. Railway waits only for an open port, so the image starts nginx once `/ready` answers 200. After auth it proxies to the runtime over loopback via `gateway_http_runtime`.
- **`runtime_host`** (bound to 127.0.0.1, internal only — **never** exposed) — everything under `/internal`: inference loop, knowledge, payment, identity, blockchain config. Owns wallet bootstrap, which runs **synchronously at startup** before it serves.
- **`web/`** (React + Vite) — built in the image's `web-builder` stage, served by nginx; talks to the gateway via the relative `/api` base URL.

So the trust boundary is: external → nginx → `gateway_host` (auth) → `runtime_host` (no auth, trusts loopback only).

### Domains and their adapters

| Domain (`src/<domain>`) | Purpose | Adapter modules implementing its ports |
| --- | --- | --- |
| `agent_reasoning` | inference loop, LLM + MCP connections, inbound turn protocols (Responses API, A2A JSON-RPC) | `agent_reasoning_http_inference` (per-provider LLM clients: anthropic/openai/bedrock/ollama/…), `agent_reasoning_http_mcp` (MCP tool calls), `agent_reasoning_http_a2a` (outbound A2A `SendMessage` + agent card for the `call_agent` self tool), `agent_reasoning_os` (commands on the agent's own machine: `os/exec`, process-group kill, capped output, background-process registry), `agent_reasoning_job` (resolves A2A tasks as `a2a_task` jobs), `agent_reasoning_mvc` (controllers), `runtime_db` (connection rows), `runtime_vault` (api keys, MCP header-auth) |
| `agent_identity` | on-chain NFT identity, ENS, wallet bootstrap | `agent_identity_blockchain` (ERC721 mint via AgentCollectionsManager, ENS text records via AgentEnsRegistry, $6022 token reads; shared RPC/transactor/signing infra; all contract bindings in `abi`), `agent_identity_http_ipfs` (image/metadata to IPFS), `agent_identity_mvc`, `runtime_db`, `runtime_vault` (wallet key), `agent_identity_access` (tells `agent_access` who the owner and agent wallets are) |
| `agent_knowledge` | conversation transcripts | `agent_knowledge_mvc`, `runtime_db`, `agent_knowledge_access` (who may read or write every conversation) |
| `agent_payment` | payment policy + rules, x402 protocol | `agent_payment_blockchain` (on-chain ERC-20 validation, Permit2 approvals sent from the Vault wallet), `agent_payment_http_x402` (x402 facilitator `/verify` + `/settle`), `agent_payment_mvc`, `runtime_db` |
| `agent_access` | who may see and configure the agent: wallets, API keys and their permissions | `agent_access_mvc`, `runtime_db` |
| `agent_job` | background jobs of any kind, run by a processor daemon on every runtime replica | `runtime_db`, `agent_job_reasoning` (runs `a2a_task` jobs through `HandleA2ATask`) |
| `runtime_common` | shared blockchain/operator config (chains, $6022 token, payment facilitators, collection managers, ENS registries) and the inference loop budget that payment timeouts follow read from settings; cross-domain ports (`SecretStorageInterface`, `UnitOfWorkFactoryInterface`) | `runtime_common_mvc` (exposes blockchain config) |
| `gateway` | auth + config proxy | `gateway_http_runtime` (HTTP client to runtime), `gateway_mvc` (fiber controllers), `gateway_mcp` (MCP tools over the same use cases) |

### Tier-services

| Tier-service | Sole owner | Everyone else uses |
| --- | --- | --- |
| Metrics / traces (OpenTelemetry) | each module's `metrics/` + `traces/` sub-package (+ `common/host_configurations/telemetry_configuration.go`) | the local `metrics`/`traces` `interfaces/` port |
| Persistence (gorm) | `*_db` (here `runtime_db`) | repository ports; models carry tags only |
| HTTP transport (fiber) | `*_mvc`, `common/mvc`, `*_host`, `gateway_mcp/controllers` | `(*response, error)` from use cases — never fiber types |
| MCP server SDK (`go-sdk` server side) | `gateway_mcp` (+ the `mcp.Server` built in `gateway_host`) | use cases, like a controller |
| Blockchain RPC (go-ethereum) | `*_blockchain` (here `agent_identity_blockchain`, `agent_payment_blockchain`; + `runtime_common` RPC infra) | service/repository ports (address/hash value-types excepted) |
| Secrets (Vault) | `*_vault` (here `runtime_vault`) | credential-store ports (e.g. `WalletCredentialsStorageInterface`) |
| IPFS | `agent_identity_http_ipfs` | port |
| Local machine (`os`, `os/exec`, `syscall`) | `agent_reasoning_os` | `CommandRunnerInterface` / `CommandHandleInterface` |
| LLM / MCP SDKs | `agent_reasoning_http_inference`, `agent_reasoning_http_mcp` | reasoning ports |
| Outbound A2A (peer agents) | `agent_reasoning_http_a2a` | `A2ARequesterInterface` |
| x402 facilitator (HTTP) | `agent_payment_http_x402` | `X402FacilitatorRequesterInterface` |

Both hosts export through `common/observability.ChangedMetricExporter`, which skips an export when no measurement was recorded since the last one, so an idle node sends nothing and can sleep; an idle series therefore goes stale in Mimir. `telemetry_configuration.go` is the same file in every 6022-labs Go service: what only one service needs is passed to `ConfigureTelemetry` as a `TelemetryOption` defined in that service only (here `agent_telemetry_options.go`).

### Conventions

- **Controllers** register into the `gateway_controllers` and `runtime_controllers` dig groups.
- **Error statuses**: `common/mvc.ErrorWriter`, details in `src/common/CLAUDE.md`. Controllers pick the success status (200/201/204).
- **Secrets**: rows store only key and header names; the values are in `runtime_vault`.
- **Integration tests** follow the style of `tests/runtime_db_integration_tests`. Database ones may loop over every supported database, unlike the shared rule.
- **Settings examples**: `gateway_host/appsettings.example.json`, `runtime_host/appsettings.example.json`.

### Commands

```bash
make build   # CI: go-build.yml
make test    # all unit tests (CI: go-unit-tests.yml)
make lint
make fmt     # golangci-lint fmt, 120-char cap
go test ./tests/<package>_unit_tests/...   # one package
```

- **Swagger docs**: `sh src/runtime_host/docs/generate_docs.sh` and `sh src/gateway_host/docs/generate_docs.sh` (or `make swagger` for both) — regenerates `*_host/docs/{docs.go,swagger.json,swagger.yaml}` from `// @` annotations. The runtime docs feed the generated gateway client, so regenerate them **before** `sh src/gateway_http_runtime/clients/generate_client.sh`.
- **Run locally**: `docker compose up` — one container runs nginx + both hosts plus Vault, Postgres, IPFS, pgAdmin; console at `http://localhost:5500`, API at `http://localhost:5500/api`. Web dev mode: `cd web && npm run dev` (proxies `/api`). Local chain: add `-f docker-compose.local-chain.yml` (Anvil `31337` + contracts deployer); its `EXPECTED_CONTRACTS` must match the `31337` entries in `src/runtime_common/settings/*.json`.
