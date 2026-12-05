package utils_test

import (
	"encoding/json"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning_http_mcp/utils"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
)

func TestWhenConvertingMcpTools(t *testing.T) {
	t.Parallel()

	t.Run("Given a tool's input schema is not a JSON object", func(t *testing.T) {
		t.Parallel()

		mcpTools := []*mcp.Tool{{Name: "search", InputSchema: json.RawMessage(`"oops"`)}}

		t.Run("Should name the tool whose schema failed", func(t *testing.T) {
			t.Parallel()

			_, err := utils.ToTools(mcpTools)

			assert.ErrorContains(t, err, "MCP tool 'search' input schema")
		})
	})

	t.Run("Given a tool without an input schema", func(t *testing.T) {
		t.Parallel()

		mcpTools := []*mcp.Tool{{Name: "search"}}

		t.Run("Should map an empty scheme", func(t *testing.T) {
			t.Parallel()

			tools, err := utils.ToTools(mcpTools)

			assert.NoError(t, err)
			if assert.Len(t, tools, 1) {
				assert.Equal(t, models.ToolInputScheme{}, tools[0].InputScheme)
			}
		})
	})

	t.Run("Given a property uses draft-04 keywords", func(t *testing.T) {
		t.Parallel()

		mcpTools := []*mcp.Tool{{Name: "search", InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {"age": {"type": "integer", "minimum": 0, "exclusiveMinimum": true, "required": true}}
		}`)}}

		t.Run("Should still map its type", func(t *testing.T) {
			t.Parallel()

			tools, err := utils.ToTools(mcpTools)

			assert.NoError(t, err)
			if assert.Len(t, tools, 1) {
				assert.Equal(t, "integer", tools[0].InputScheme.Properties["age"].Type)
			}
		})
	})

	t.Run("Given a property also allows null", func(t *testing.T) {
		t.Parallel()

		mcpTools := []*mcp.Tool{{Name: "search", InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {"limit": {"type": ["null", "integer"]}}
		}`)}}

		t.Run("Should keep its non-null type", func(t *testing.T) {
			t.Parallel()

			tools, err := utils.ToTools(mcpTools)

			assert.NoError(t, err)
			if assert.Len(t, tools, 1) {
				assert.Equal(t, "integer", tools[0].InputScheme.Properties["limit"].Type)
			}
		})
	})

	t.Run("Given the schema describes extra properties with a sub-schema", func(t *testing.T) {
		t.Parallel()

		mcpTools := []*mcp.Tool{{Name: "search", InputSchema: json.RawMessage(`{
			"type": "object",
			"additionalProperties": {"type": "string"}
		}`)}}

		t.Run("Should allow additional properties", func(t *testing.T) {
			t.Parallel()

			tools, err := utils.ToTools(mcpTools)

			assert.NoError(t, err)
			if assert.Len(t, tools, 1) {
				assert.True(t, tools[0].InputScheme.AdditionalProperties)
			}
		})
	})

	t.Run("Given the schema forbids extra properties", func(t *testing.T) {
		t.Parallel()

		mcpTools := []*mcp.Tool{{Name: "search", InputSchema: json.RawMessage(`{
			"type": "object",
			"additionalProperties": false
		}`)}}

		t.Run("Should not allow additional properties", func(t *testing.T) {
			t.Parallel()

			tools, err := utils.ToTools(mcpTools)

			assert.NoError(t, err)
			if assert.Len(t, tools, 1) {
				assert.False(t, tools[0].InputScheme.AdditionalProperties)
			}
		})
	})

	t.Run("Given a property's items is a tuple", func(t *testing.T) {
		t.Parallel()

		mcpTools := []*mcp.Tool{{Name: "search", InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {"point": {"type": "array", "items": [{"type": "number"}, {"type": "number"}]}}
		}`)}}

		t.Run("Should leave its items untyped", func(t *testing.T) {
			t.Parallel()

			tools, err := utils.ToTools(mcpTools)

			assert.NoError(t, err)
			if assert.Len(t, tools, 1) {
				assert.Equal(t, &models.ToolInputSchemeProperty{}, tools[0].InputScheme.Properties["point"].Items)
			}
		})
	})

	t.Run("Given a property is a boolean schema", func(t *testing.T) {
		t.Parallel()

		mcpTools := []*mcp.Tool{{Name: "search", InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {"anything": true}
		}`)}}

		t.Run("Should map it to an untyped property", func(t *testing.T) {
			t.Parallel()

			tools, err := utils.ToTools(mcpTools)

			assert.NoError(t, err)
			if assert.Len(t, tools, 1) {
				assert.Equal(t, models.ToolInputSchemeProperty{}, tools[0].InputScheme.Properties["anything"])
			}
		})
	})

	t.Run("Given a tool", func(t *testing.T) {
		t.Parallel()

		mcpTools := []*mcp.Tool{{
			Name:        "search",
			Description: "search tool",
			InputSchema: json.RawMessage(`{
				"$schema": "https://json-schema.org/draft/2020-12/schema",
				"type": "object",
				"properties": {
					"query": {"type": "string", "description": "what to search"},
					"tags": {"type": "array", "items": {"type": "string"}}
				},
				"required": ["query"]
			}`),
		}}

		t.Run("Should map its name and description", func(t *testing.T) {
			t.Parallel()

			tools, err := utils.ToTools(mcpTools)

			assert.NoError(t, err)
			if assert.Len(t, tools, 1) {
				assert.Equal(t, "search", tools[0].Name)
				assert.Equal(t, "search tool", tools[0].Description)
			}
		})

		t.Run("Should map its input scheme", func(t *testing.T) {
			t.Parallel()

			tools, err := utils.ToTools(mcpTools)

			description := "what to search"
			expected := models.ToolInputScheme{
				Type:     "object",
				Required: []string{"query"},
				Schema:   "https://json-schema.org/draft/2020-12/schema",
				Properties: map[string]models.ToolInputSchemeProperty{
					"query": {Type: "string", Description: &description},
					"tags":  {Type: "array", Items: &models.ToolInputSchemeProperty{Type: "string"}},
				},
			}
			assert.NoError(t, err)
			if assert.Len(t, tools, 1) {
				assert.Equal(t, expected, tools[0].InputScheme)
			}
		})
	})
}
