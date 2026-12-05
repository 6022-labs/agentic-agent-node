#!/usr/bin/env sh
set -eu

# Regenerates the x402 facilitator HTTP client from facilitator.swagger.v3.yaml,
# a copy of agentic-x402-facilitator's src/x402_facilitator_host/docs/swagger.v3.yaml.

CLIENTS_DIR="$(CDPATH= cd -- "$(dirname "$0")" && pwd)"
SPEC_PATH="${CLIENTS_DIR}/facilitator.swagger.v3.yaml"
OUTPUT_FILE="${CLIENTS_DIR}/oapi_client.gen.go"
SANITIZED_SPEC="$(mktemp -t facilitator-spec-XXXXXX).yaml"
trap 'rm -f "${SANITIZED_SPEC}"' EXIT

OAPI_CODEGEN_VERSION="v2.5.1"

# swag v2 emits each request body as `oneOf: [object, $ref]`, which oapi-codegen
# turns into an opaque union that marshals to {}. Keep only the $ref.
echo "[1/2] Collapsing request body unions for oapi-codegen"
perl -0pe "s/oneOf:\n\s*- type: object\n\s*- (\\\$ref: '[^']+')\n\s*description: [^\n]*\n\s*summary: [^\n]*\n/\$1\n/g" \
	<"${SPEC_PATH}" >"${SANITIZED_SPEC}"

echo "[2/2] Generating x402 facilitator client with oapi-codegen ${OAPI_CODEGEN_VERSION}"
(
	cd "${CLIENTS_DIR}"
	go run "github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@${OAPI_CODEGEN_VERSION}" \
		-generate types,client \
		-package clients \
		-o "${OUTPUT_FILE}" \
		"${SANITIZED_SPEC}"
)

echo "Done"
