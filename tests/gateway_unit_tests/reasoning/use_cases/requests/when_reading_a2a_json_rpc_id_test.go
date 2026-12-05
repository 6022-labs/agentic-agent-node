package requests_test

import (
	"encoding/json"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/gateway/reasoning/use_cases/requests"
	"github.com/stretchr/testify/assert"
)

func TestWhenReadingA2AJsonRpcId(t *testing.T) {
	t.Parallel()

	t.Run("Given a JSON-RPC envelope", func(t *testing.T) {
		t.Parallel()

		request := &requests.SendA2AMessageRequest{Body: json.RawMessage(`{"jsonrpc":"2.0","id":7,"method":"x"}`)}

		t.Run("Should return its id verbatim", func(t *testing.T) {
			t.Parallel()

			assert.JSONEq(t, `7`, string(request.JsonRpcId()))
		})
	})

	t.Run("Given a body that is not JSON", func(t *testing.T) {
		t.Parallel()

		request := &requests.SendA2AMessageRequest{Body: json.RawMessage(`{`)}

		t.Run("Should return no id", func(t *testing.T) {
			t.Parallel()

			assert.Nil(t, request.JsonRpcId())
		})
	})

	t.Run("Given a JSON body that is no JSON-RPC envelope", func(t *testing.T) {
		t.Parallel()

		request := &requests.SendA2AMessageRequest{Body: json.RawMessage(`{"id":"1","params":[]}`)}

		t.Run("Should return no id", func(t *testing.T) {
			t.Parallel()

			assert.Nil(t, request.JsonRpcId())
		})
	})
}
