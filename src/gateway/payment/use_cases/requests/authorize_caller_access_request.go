package requests

// AuthorizeCallerAccessRequest is every credential a gated route's caller may present, read raw from its headers.
type AuthorizeCallerAccessRequest struct {
	Authorization    string
	PaymentSignature string
}
