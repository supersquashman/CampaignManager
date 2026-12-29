// Package apperror holds sentinel errors that services return and httpx maps to status codes.
package apperror

import "errors"

var (
	ErrNotFound  = errors.New("not found")
	ErrForbidden = errors.New("forbidden")
)
