// Package domain provides core entities and errors for the Scentra engine.
package domain

import "errors"

// Common errors used across the engine.
var (
	ErrInvalidDimension = errors.New("invalid dimension name")
	ErrInvalidDirection = errors.New("direction must be +1 or -1")
	ErrInvalidSPLValue  = errors.New("SPL value must be between 1 and 5")
)
