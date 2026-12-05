package errors

import "fmt"

// PaymentRequiredError maps to HTTP 402: the payment was refused or could not settle; Cause is logged, never sent.
type PaymentRequiredError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Cause   error  `json:"-"`
}

func NewPaymentRequiredError(code, message string, cause error) *PaymentRequiredError {
	return &PaymentRequiredError{Code: code, Message: message, Cause: cause}
}

func (e *PaymentRequiredError) Error() string {
	if e.Cause == nil {
		return fmt.Sprintf("%s: %s", e.Code, e.Message)
	}
	return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Cause)
}

func (e *PaymentRequiredError) Unwrap() error {
	return e.Cause
}
