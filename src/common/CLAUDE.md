# Common

## Errors

- **Errors → HTTP**: use cases fail with concrete types from `common/errors`, mapped by `errors.NewClassifiedError` and logged by `common/mvc.ErrorWriter`, also the fiber `ErrorHandler` (500s log their cause and answer a generic message; 502s log their hidden `Cause` and answer a fixed message, never the dependency's error text): `ValidationError`/`BadRequestError`→400, `UnauthorizedError`→401, `PaymentRequiredError`→402, `ForbiddenError`→403, `NotFoundError`→404, `ConflictError`→409, `UnavailableError`→502, `InternalError`→500; a plain error → 500.
- Controllers pick the success status (200/201/204).

## JSON-RPC errors (A2A)

- The JSON-RPC A2A routes answer errors with `ErrorWriter.WriteJsonRpc` instead: HTTP 200 with a JSON-RPC `error` (`ValidationError`→-32602, undecodable body→-32700/-32600, server faults→-32603, a use case's `JsonRpcError` as is; a `PaymentRequiredError` stays HTTP 402).
- The runtime's `/internal/a2a` owns that mapping: its body wraps the call and the verified payment (`{request, payment}`) and its answer wraps the JSON-RPC response (`{response, turnServed, paymentReceipt}`, errors via `WriteWrappedJsonRpc`).
- The gateway's `/a2a` relays `response` verbatim and flags any call that served no turn, or a runtime failure (written as a JSON-RPC error itself), `NotBillableLocal` so the x402 gate releases its nonce.
