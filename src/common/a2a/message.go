package a2a

import (
	"bytes"
	"encoding/json"
	"strings"
)

// Message is the ProtoJSON of an A2A Message.
type Message struct {
	MessageId string `json:"messageId"`
	Role      string `json:"role"`
	Parts     []Part `json:"parts"`
	ContextId string `json:"contextId,omitempty"`
	TaskId    string `json:"taskId,omitempty"`
	// Metadata carries extension data, such as a2a-x402's payment status and receipts.
	Metadata map[string]any `json:"metadata,omitempty"`
}

// Part is the ProtoJSON Part oneof; 6022 agents only exchange text, the other variants are read to refuse them.
type Part struct {
	Text string          `json:"text"`
	Raw  json.RawMessage `json:"raw,omitempty"  swaggertype:"string"`
	Url  string          `json:"url,omitempty"`
	Data json.RawMessage `json:"data,omitempty" swaggertype:"object"`
}

// IsNonText is a raw, url or data part; a serializer writing unset oneof fields as null is still text.
func (p Part) IsNonText() bool {
	return p.isSet(p.Raw) || p.isSet(p.Data) || strings.TrimSpace(p.Url) != ""
}

func (p Part) isSet(value json.RawMessage) bool {
	trimmed := bytes.TrimSpace(value)
	return len(trimmed) != 0 && !bytes.Equal(trimmed, []byte("null"))
}

// Text joins the text of every part.
func (m *Message) Text() string {
	var builder strings.Builder
	for _, part := range m.Parts {
		builder.WriteString(part.Text)
	}
	return builder.String()
}
