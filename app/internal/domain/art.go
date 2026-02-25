// Package domain contains stable domain models and intrinsic domain errors.
package domain

import "errors"

// Mode represents the operation mode.
type Mode string

const (
	ModeDecode Mode = "decode"
	ModeEncode Mode = "encode"
)

// Request is the input passed from presentation to service.
type Request struct {
	Mode      Mode
	Input     string
	MultiLine bool
}

// Result is the use-case output.
type Result struct {
	Output string
}

// ValidationError represents user input problems.
type ValidationError struct {
	Msg string
}

func (e ValidationError) Error() string {
	if e.Msg == "" {
		return "validation error"
	}
	return e.Msg
}

// NewValidationError creates a domain validation error.
func NewValidationError(msg string) error {
	return ValidationError{Msg: msg}
}

// IsValidationError reports whether err is a domain validation error.
func IsValidationError(err error) bool {
	var v ValidationError
	return err != nil && errors.As(err, &v)
}
