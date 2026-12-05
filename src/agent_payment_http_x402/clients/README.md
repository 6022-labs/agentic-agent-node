# agent_payment_http_x402 clients

`oapi_client.gen.go` is the generated HTTP transport the runtime uses to reach an
x402 facilitator. It is produced by `oapi-codegen` (pinned `v2.5.1`,
`-generate types,client`) from `facilitator.swagger.v3.yaml`, a copy of
`agentic-x402-facilitator`'s `src/x402_facilitator_host/docs/swagger.v3.yaml`.

Do not edit `oapi_client.gen.go` by hand. To refresh after the facilitator API changes:

```sh
cp ../agentic-x402-facilitator/src/x402_facilitator_host/docs/swagger.v3.yaml \
	src/agent_payment_http_x402/clients/facilitator.swagger.v3.yaml
sh src/agent_payment_http_x402/clients/generate_client.sh
```

Each network configures its own facilitator, so `FacilitatorClientFactory` builds a
client per base url. `../services/x402_facilitator_requester.go` maps the
`common/x402` types to and from the generated ones.
