package utils_test

import (
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning_http_mcp/utils"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
)

func TestWhenConvertingToToolResult(t *testing.T) {
	t.Parallel()

	t.Run("Given a tool result", func(t *testing.T) {
		t.Parallel()

		result := &mcp.CallToolResult{
			IsError:           true,
			Content:           []mcp.Content{&mcp.TextContent{Text: "found"}},
			StructuredContent: map[string]any{"hits": 1},
		}

		t.Run("Should keep its content", func(t *testing.T) {
			t.Parallel()

			output, err := utils.ToToolResult(result)

			assert.NoError(t, err)
			assert.Equal(t, []any{map[string]any{"type": "text", "text": "found"}}, output["content"])
		})

		t.Run("Should keep its structured content", func(t *testing.T) {
			t.Parallel()

			output, err := utils.ToToolResult(result)

			assert.NoError(t, err)
			assert.Equal(t, map[string]any{"hits": 1.0}, output["structuredContent"])
		})

		t.Run("Should keep its error flag", func(t *testing.T) {
			t.Parallel()

			output, err := utils.ToToolResult(result)

			assert.NoError(t, err)
			assert.Equal(t, true, output["isError"])
		})
	})
}
