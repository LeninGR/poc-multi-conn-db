package err

import "errors"

// Domain errors - business logic failures
var (
	// ErrCustomerNotFound indicates the requested customer doesn't exist
	ErrCustomerNotFound = errors.New("customer not found")

	// ErrDatabaseConnection indicates a database connection failure
	ErrDatabaseConnection = errors.New("database connection error")

	// ErrInvalidCustomerID indicates malformed customer ID format
	ErrInvalidCustomerID = errors.New("invalid customer ID format")

	// ErrPurchaseDatabaseUnavailable indicates purchase DB is unreachable
	ErrPurchaseDatabaseUnavailable = errors.New("purchase database unavailable")

	// ErrCustomerDatabaseUnavailable indicates customer DB is unreachable
	ErrCustomerDatabaseUnavailable = errors.New("customer database unavailable")
)

// DomainError wraps errors with additional context
type DomainError struct {
	Err     error
	Message string
	Code    string
}

func (e *DomainError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return e.Err.Error()
}

func (e *DomainError) Unwrap() error {
	return e.Err
}

// NewDomainError creates a new domain error with context
func NewDomainError(err error, message, code string) *DomainError {
	return &DomainError{
		Err:     err,
		Message: message,
		Code:    code,
	}
}

// Error codes for API responses
const (
	CodeCustomerNotFound            = "customer_not_found"
	CodeCustomerDatabaseUnavailable = "customer_database_unavailable"
	CodePurchaseDatabaseUnavailable = "purchase_database_unavailable"
	CodeDatabaseUnavailable         = "database_unavailable"
	CodeInvalidCustomerID           = "invalid_customer_id"
	CodeInternalError               = "internal_error"
	CodePartialResponse             = "partial_response"
)
