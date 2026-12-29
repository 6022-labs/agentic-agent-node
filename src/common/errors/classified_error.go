package errors

import "net/http"

// ClassifiedError is how every transport reports an application error; Cause is logged, never returned.
type ClassifiedError struct {
	Status int
	Code   string
	Body   any
	Cause  error
}

// NewClassifiedError maps an application error once for every transport; an unknown error becomes internal.
func NewClassifiedError(err error) *ClassifiedError {
	switch e := err.(type) {
	case *ValidationError:
		return &ClassifiedError{Status: http.StatusBadRequest, Body: e}
	case *BadRequestError:
		return &ClassifiedError{Status: http.StatusBadRequest, Code: e.Code, Body: e}
	case *UnauthorizedError:
		return &ClassifiedError{Status: http.StatusUnauthorized, Code: e.Code, Body: e}
	case *ForbiddenError:
		return &ClassifiedError{Status: http.StatusForbidden, Code: e.Code, Body: e}
	case *PaymentRequiredError:
		return &ClassifiedError{Status: http.StatusPaymentRequired, Code: e.Code, Body: e, Cause: e.Cause}
	case *NotFoundError:
		return &ClassifiedError{Status: http.StatusNotFound, Code: e.Code, Body: e}
	case *ConflictError:
		return &ClassifiedError{Status: http.StatusConflict, Code: e.Code, Body: e}
	case *UnavailableError:
		return &ClassifiedError{Status: http.StatusBadGateway, Code: e.Code, Body: e, Cause: e.Cause}
	case *InternalError:
		return &ClassifiedError{Status: http.StatusInternalServerError, Code: e.Code, Body: e, Cause: e.Cause}
	default:
		return NewClassifiedError(NewInternalError("internal_error", err))
	}
}

// Failed reports a server-side failure rather than a rejected request.
func (c *ClassifiedError) Failed() bool {
	return c.Status >= http.StatusInternalServerError
}
