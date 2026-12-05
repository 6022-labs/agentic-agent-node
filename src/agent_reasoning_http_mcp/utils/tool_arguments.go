package utils

import (
	"fmt"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/models"
)

// ToToolArguments coerces the model's arguments to the types the tool's scheme declares.
func ToToolArguments(inputScheme models.ToolInputScheme, input map[string]any) map[string]any {
	if input == nil {
		return nil
	}

	if len(inputScheme.Properties) == 0 {
		return input
	}

	// Work on a shallow copy to avoid mutating the caller's map
	fixed := make(map[string]any, len(input))
	for k, v := range input {
		fixed[k] = v
	}

	for name, prop := range inputScheme.Properties {
		val, ok := fixed[name]
		if !ok {
			continue
		}

		switch prop.Type {
		case "string":
			// If schema expects string but value is number/bool/[]byte, coerce to string
			switch typedVal := val.(type) {
			case float64, float32, int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, bool:
				fixed[name] = fmt.Sprint(typedVal)
			default:
				// no-op
			}
		default:
			// Additional coercions can be added here if needed (e.g. numeric strings to numbers).
		}
	}

	return fixed
}
