package errors

import "net/http"

const CodeCarOwnerNotFound = 1001

type Error struct {
	status int
	code   string
	reason string
	cause  error
}

func (e *Error) Error() string         { return e.reason }
func (e *Error) Unwrap() error         { return e.cause }
func (e *Error) GetStatusCode() int    { return e.status }
func (e *Error) GetPublicText() string { return "users.errors." + e.code }

// Code supplies the JSON-RPC error code used by the generated transport.
func (e *Error) Code() int {
	switch e.code {
	case "badRequest":
		return -32602
	case "carOwnerNotFound":
		return CodeCarOwnerNotFound
	default:
		return -32603
	}
}

func BadRequest(reason string) *Error {
	return &Error{status: http.StatusBadRequest, code: "badRequest", reason: reason}
}

func Unauthorized() *Error {
	return &Error{status: http.StatusUnauthorized, code: "invalidUserId", reason: "X-User-Id must contain a valid UUID"}
}

func Forbidden() *Error {
	return &Error{status: http.StatusForbidden, code: "forbidden", reason: "access denied"}
}

func ProfileNotFound() *Error {
	return &Error{status: http.StatusNotFound, code: "profileNotFound", reason: "profile not found"}
}

func CarOwnerNotFound() *Error {
	return &Error{status: http.StatusNotFound, code: "carOwnerNotFound", reason: "car owner not found"}
}

func InternalServerError(cause error) *Error {
	return &Error{status: http.StatusInternalServerError, code: "internalServerError", reason: "internal server error", cause: cause}
}
