package utils_test

import (
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning_http_mcp/utils"
	"github.com/stretchr/testify/assert"
)

func TestWhenConvertingToToolArguments(t *testing.T) {
	t.Parallel()

	t.Run("Given no input", func(t *testing.T) {
		t.Parallel()

		inputScheme := models.ToolInputScheme{
			Properties: map[string]models.ToolInputSchemeProperty{"query": {Type: "string"}},
		}

		t.Run("Should return no arguments", func(t *testing.T) {
			t.Parallel()

			arguments := utils.ToToolArguments(inputScheme, nil)

			assert.Nil(t, arguments)
		})
	})

	t.Run("Given a scheme without properties", func(t *testing.T) {
		t.Parallel()

		input := map[string]any{"query": 42.0}

		t.Run("Should return the input as is", func(t *testing.T) {
			t.Parallel()

			arguments := utils.ToToolArguments(models.ToolInputScheme{}, input)

			assert.Equal(t, map[string]any{"query": 42.0}, arguments)
		})
	})

	t.Run("Given a string property receives a number", func(t *testing.T) {
		t.Parallel()

		inputScheme := models.ToolInputScheme{
			Properties: map[string]models.ToolInputSchemeProperty{"query": {Type: "string"}},
		}

		t.Run("Should send it as a string", func(t *testing.T) {
			t.Parallel()

			arguments := utils.ToToolArguments(inputScheme, map[string]any{"query": 42.0})

			assert.Equal(t, "42", arguments["query"])
		})

		t.Run("Should leave the caller's input untouched", func(t *testing.T) {
			t.Parallel()

			input := map[string]any{"query": 42.0}

			utils.ToToolArguments(inputScheme, input)

			assert.Equal(t, 42.0, input["query"])
		})
	})

	t.Run("Given a string property receives a boolean", func(t *testing.T) {
		t.Parallel()

		inputScheme := models.ToolInputScheme{
			Properties: map[string]models.ToolInputSchemeProperty{"query": {Type: "string"}},
		}

		t.Run("Should send it as a string", func(t *testing.T) {
			t.Parallel()

			arguments := utils.ToToolArguments(inputScheme, map[string]any{"query": true})

			assert.Equal(t, "true", arguments["query"])
		})
	})

	t.Run("Given a non-string property receives a number", func(t *testing.T) {
		t.Parallel()

		inputScheme := models.ToolInputScheme{
			Properties: map[string]models.ToolInputSchemeProperty{"limit": {Type: "integer"}},
		}

		t.Run("Should keep the number", func(t *testing.T) {
			t.Parallel()

			arguments := utils.ToToolArguments(inputScheme, map[string]any{"limit": 3.0})

			assert.Equal(t, 3.0, arguments["limit"])
		})
	})
}
