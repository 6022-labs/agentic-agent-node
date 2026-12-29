# Identity

Identity resolves lazily.

- `AgentIdentity` is absent until an NFT is minted; `ErrIdentityNotFound` is the shared sentinel returned by both the in-process resolver and the gateway HTTP client.
- `RegistrationReconciler` loads confirmed on-chain facts (owner, creator, token) and persists them into the agent + registration-state rows (used by check-mint and self-register).
