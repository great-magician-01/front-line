package store

import "errors"

var (
	// ErrNotFound means the requested edition, version, follow-up or run does not exist.
	ErrNotFound = errors.New("not found")
	// ErrIdempotencyConflict means an idempotency key was reused with a different payload.
	ErrIdempotencyConflict = errors.New("idempotency conflict")
)

// ConflictError reports a state machine or concurrent-state conflict (HTTP 409).
type ConflictError struct {
	Message string
}

func (e *ConflictError) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}

// ValidationError reports semantic content validation failure (HTTP 422).
type ValidationError struct {
	Code    string
	Message string
}

func (e *ValidationError) Error() string {
	if e == nil {
		return ""
	}
	if e.Code == "" {
		return e.Message
	}
	return e.Code + ": " + e.Message
}
