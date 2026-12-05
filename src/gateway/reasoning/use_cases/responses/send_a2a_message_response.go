package responses

import "encoding/json"

// SendA2AMessageResponse is the runtime's JSON-RPC answer, written back verbatim.
type SendA2AMessageResponse struct {
	Body json.RawMessage
	// TurnServed is true only when the runtime ran a turn, the one call x402 may settle.
	TurnServed bool
	// PaymentReceipt goes out through the access gate (x402: PAYMENT-RESPONSE), never in the body.
	PaymentReceipt json.RawMessage
}
