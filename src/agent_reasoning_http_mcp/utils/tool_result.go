package utils

import (
	"encoding/json"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ToToolResult hands the model every field of the result, not only its content.
func ToToolResult(result *mcp.CallToolResult) (map[string]any, error) {
	encoded, err := json.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("failed to encode MCP tool result: %w", err)
	}

	var output map[string]any
	if err := json.Unmarshal(encoded, &output); err != nil {
		return nil, fmt.Errorf("failed to decode MCP tool result: %w", err)
	}
	return output, nil
}
