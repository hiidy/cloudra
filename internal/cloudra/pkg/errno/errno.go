package errno

import (
	"fmt"
	"net/http"
)

// Errno represents a business error with HTTP status code.
type Errno struct {
	HTTP    int    // HTTP status code
	Code    int    // Business error code
	Message string // Error message
	cause   error  // Underlying error
}

// Error implements the error interface.
func (e *Errno) Error() string {
	if e.cause != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.cause)
	}
	return e.Message
}

// Unwrap returns the underlying error.
func (e *Errno) Unwrap() error {
	return e.cause
}

// Wrap wraps an underlying error.
func (e *Errno) Wrap(err error) *Errno {
	return &Errno{
		HTTP:    e.HTTP,
		Code:    e.Code,
		Message: e.Message,
		cause:   err,
	}
}

// WithMessage returns a copy with a custom message.
func (e *Errno) WithMessage(msg string) *Errno {
	return &Errno{
		HTTP:    e.HTTP,
		Code:    e.Code,
		Message: msg,
		cause:   e.cause,
	}
}

// WithMessagef returns a copy with a formatted custom message.
func (e *Errno) WithMessagef(format string, args ...any) *Errno {
	return &Errno{
		HTTP:    e.HTTP,
		Code:    e.Code,
		Message: fmt.Sprintf(format, args...),
		cause:   e.cause,
	}
}

// Is checks if the target error matches this Errno's code.
func (e *Errno) Is(target error) bool {
	t, ok := target.(*Errno)
	if !ok {
		return false
	}
	return e.Code == t.Code
}

// New creates a new Errno.
func New(httpCode, bizCode int, message string) *Errno {
	return &Errno{
		HTTP:    httpCode,
		Code:    bizCode,
		Message: message,
	}
}

// Common errors.
var (
	// Success
	OK = New(http.StatusOK, 0, "success")

	// 4xx Client errors
	ErrBadRequest          = New(http.StatusBadRequest, 100001, "bad request")
	ErrUnauthorized        = New(http.StatusUnauthorized, 100002, "unauthorized")
	ErrForbidden           = New(http.StatusForbidden, 100003, "forbidden")
	ErrNotFound            = New(http.StatusNotFound, 100004, "resource not found")
	ErrConflict            = New(http.StatusConflict, 100005, "resource conflict")
	ErrValidation          = New(http.StatusBadRequest, 100006, "validation failed")
	ErrInvalidToken        = New(http.StatusUnauthorized, 100007, "invalid or expired token")
	ErrInvalidTokenType    = New(http.StatusUnauthorized, 100008, "invalid token type")
	ErrTokenInvalidated    = New(http.StatusUnauthorized, 100009, "token invalidated")
	ErrMissingAuthHeader   = New(http.StatusUnauthorized, 100010, "missing authorization header")
	ErrInvalidAuthFormat   = New(http.StatusUnauthorized, 100011, "invalid authorization header format")
	ErrAccountNotActive    = New(http.StatusForbidden, 100012, "account is not active")
	ErrInvalidCredentials  = New(http.StatusUnauthorized, 100013, "invalid email or password")
	ErrWeakPassword        = New(http.StatusBadRequest, 100014, "password does not meet requirements")

	// User errors
	ErrUserNotFound     = New(http.StatusNotFound, 200001, "user not found")
	ErrEmailExists      = New(http.StatusConflict, 200002, "email already registered")
	ErrUserCreateFailed = New(http.StatusInternalServerError, 200003, "failed to create user")

	// File errors
	ErrFileNotFound     = New(http.StatusNotFound, 300001, "file not found")
	ErrFileRequired     = New(http.StatusBadRequest, 300002, "file is required")
	ErrInvalidParent    = New(http.StatusBadRequest, 300003, "parent is not a folder")
	ErrParentNotFound   = New(http.StatusNotFound, 300004, "parent folder not found")
	ErrFolderNotEmpty   = New(http.StatusBadRequest, 300005, "folder is not empty")
	ErrCannotDownload   = New(http.StatusBadRequest, 300006, "cannot download a folder")
	ErrFileCreateFailed = New(http.StatusInternalServerError, 300007, "failed to create file")
	ErrFileReadFailed   = New(http.StatusInternalServerError, 300008, "failed to read file")
	ErrFileSaveFailed   = New(http.StatusInternalServerError, 300009, "failed to save file")
	ErrFileDeleteFailed = New(http.StatusInternalServerError, 300010, "failed to delete file")
	ErrFileListFailed   = New(http.StatusInternalServerError, 300011, "failed to list files")

	// Entity errors
	ErrEntityNotFound = New(http.StatusNotFound, 400001, "entity not found")

	// 5xx Server errors
	ErrInternal         = New(http.StatusInternalServerError, 500001, "internal server error")
	ErrDatabase         = New(http.StatusInternalServerError, 500002, "database error")
	ErrTokenGeneration  = New(http.StatusInternalServerError, 500003, "failed to generate token")
	ErrPasswordHash     = New(http.StatusInternalServerError, 500004, "failed to hash password")
	ErrStorageInit      = New(http.StatusInternalServerError, 500005, "failed to initialize storage")
	ErrStorageOperation = New(http.StatusInternalServerError, 500006, "storage operation failed")
)

// Decode attempts to extract an Errno from an error.
// Returns ErrInternal if not an Errno.
func Decode(err error) *Errno {
	if err == nil {
		return OK
	}
	if e, ok := err.(*Errno); ok {
		return e
	}
	return ErrInternal.Wrap(err)
}
