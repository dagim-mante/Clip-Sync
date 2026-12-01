package apperr

import "net/http"

type Error struct {
	Status  int
	Code    string
	Message string
	Fields  map[string]string
	Err     error // internal error, not sent to client
}

func (e *Error) Error() string {
	if e.Err != nil {
		return e.Code + ": " + e.Err.Error()
	}

	return e.Code + ": " + e.Message
}

func (e *Error) Unwrap() error { return e.Err }

var (
	ErrInvalidCredentials = &Error{Status: http.StatusUnauthorized, Code: "invalid_credentials", Message: "Invalid email or password"}
	ErrUnauthorized       = &Error{Status: http.StatusUnauthorized, Code: "unauthorized", Message: "Authentication required"}
	ErrInvalidToken       = &Error{Status: http.StatusUnauthorized, Code: "invalid_token", Message: "Invalid token"}
	ErrTokenExpired       = &Error{Status: http.StatusUnauthorized, Code: "token_expired", Message: "Token expired"}
	ErrEmailTaken         = &Error{Status: http.StatusConflict, Code: "email_taken", Message: "An account with this email already exists"}
	ErrNotFound           = &Error{Status: http.StatusNotFound, Code: "not_found", Message: "Not found"}
	ErrInternal           = &Error{Status: http.StatusInternalServerError, Code: "internal_error", Message: "Something went wrong"}
)

func BadRequest(code, msg string) *Error {
	return &Error{Status: http.StatusBadRequest, Code: code, Message: msg}
}

func Validation(fields map[string]string) *Error {
	return &Error{Status: http.StatusUnprocessableEntity, Code: "validation_failed", Message: "Some fields are invalid", Fields: fields}
}
