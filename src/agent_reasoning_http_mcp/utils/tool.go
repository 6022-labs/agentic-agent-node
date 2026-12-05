package utils

import (
	"encoding/json"
	"fmt"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/models"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ToTools reads each input schema as plain JSON, so a keyword the agent ignores can never fail its tool.
func ToTools(mcpTools []*mcp.Tool) ([]*models.Tool, error) {
	tools := make([]*models.Tool, 0, len(mcpTools))
	for _, mcpTool := range mcpTools {
		inputScheme, err := toToolInputScheme(mcpTool.InputSchema)
		if err != nil {
			return nil, fmt.Errorf("failed to decode MCP tool '%s' input schema: %w", mcpTool.Name, err)
		}

		tools = append(tools, &models.Tool{
			Name:        mcpTool.Name,
			Description: mcpTool.Description,
			InputScheme: inputScheme,
		})
	}
	return tools, nil
}

func toToolInputScheme(inputSchema any) (models.ToolInputScheme, error) {
	encoded, err := json.Marshal(inputSchema)
	if err != nil {
		return models.ToolInputScheme{}, err
	}

	var schema map[string]any
	if err := json.Unmarshal(encoded, &schema); err != nil {
		return models.ToolInputScheme{}, err
	}

	schemaUri, _ := schema["$schema"].(string)
	inputScheme := models.ToolInputScheme{
		Type:                 schemaType(schema["type"]),
		Required:             requiredNames(schema["required"]),
		AdditionalProperties: allowsAdditionalProperties(schema["additionalProperties"]),
		Schema:               schemaUri,
	}
	properties, _ := schema["properties"].(map[string]any)
	for name, property := range properties {
		if inputScheme.Properties == nil {
			inputScheme.Properties = make(map[string]models.ToolInputSchemeProperty, len(properties))
		}
		inputScheme.Properties[name] = toToolInputSchemeProperty(property)
	}
	return inputScheme, nil
}

// toToolInputSchemeProperty maps a boolean or tuple sub-schema to an empty property: neither has one shape.
func toToolInputSchemeProperty(value any) models.ToolInputSchemeProperty {
	schema, isObject := value.(map[string]any)
	if !isObject {
		return models.ToolInputSchemeProperty{}
	}

	property := models.ToolInputSchemeProperty{Type: schemaType(schema["type"])}
	if description, ok := schema["description"].(string); ok {
		property.Description = &description
	}
	if items, ok := schema["items"]; ok && items != nil {
		itemsProperty := toToolInputSchemeProperty(items)
		property.Items = &itemsProperty
	}
	return property
}

// schemaType keeps the first non-null type of a nullable schema, since providers take a single type.
func schemaType(value any) string {
	switch typed := value.(type) {
	case string:
		return typed
	case []any:
		for _, entry := range typed {
			if name, ok := entry.(string); ok && name != "null" {
				return name
			}
		}
	}
	return ""
}

func requiredNames(value any) []string {
	entries, ok := value.([]any)
	if !ok {
		return nil
	}

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if name, ok := entry.(string); ok {
			names = append(names, name)
		}
	}
	return names
}

// allowsAdditionalProperties reads a sub-schema as allowing them: it only constrains the extra properties.
func allowsAdditionalProperties(value any) bool {
	switch allowed := value.(type) {
	case bool:
		return allowed
	case map[string]any:
		return true
	}
	return false
}
