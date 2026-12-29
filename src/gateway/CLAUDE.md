# Gateway

Receiving and settling payments: `src/agent_payment/CLAUDE.md`. Who may see and configure the agent: `src/agent_access/CLAUDE.md`.

## Caller identity

- **Caller identity** is resolved in the gateway, never the runtime: `AuthorizeCallerAccess` (`gateway/payment`) tries each `gateway/core` `CallerResolverInterface` (dig group `gateway_caller_resolvers`, ordered by `Priority()`: `JwtCallerResolver` then `SignInWithXCallerResolver`); the first that proves the caller wins, and a refused credential only lends its code (`invalid_token`, `invalid_siwx_*`) to the 402 when the runtime gave none, so the caller can still pay.
- The runtime stays protocol-neutral: it takes a proven `address` plus, for a single-use proof, an `addressProof` (`nonce` of 1–78 `[A-Za-z0-9:_-]` the gateway already namespaced, and `expiresAt`) which it claims in `payment_receive_nonces` when it buys free access.

## Sign-In-With-X

- **Sign-In-With-X** (x402 `sign-in-with-x` extension): the gateway always offers a sign-in-with-x challenge in the 402, on the agent's configured EVM chains (`SignInWithXChallenger` reads them through `BlockchainConfigClientInterface`; none configured, or the read fails, and the 402 goes out without it); a sign-in only buys free access (a paid call identifies its payer by its own payment signature).
- It adds `extensions["sign-in-with-x"]`, an EIP-4361 challenge for `agent_identity.runtime_url` + `gateway.public_prefix` + the route (eip191, ttl `sign_in_with_x.challenge_ttl_seconds`) whose nonce is 8 random bytes plus an HMAC (JWT signing key) over every other field, so `gateway/core`'s `SignInWithXVerifier` checks a `SIGN-IN-WITH-X` proof statelessly (a refused proof is a 402 `invalid_siwx_*`, never a 401) and `SignInWithXCallerResolver` hands its wallet to the runtime with the proof `siwx:<nonce>`, so each proof works once.
