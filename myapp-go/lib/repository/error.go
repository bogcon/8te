package repository

import (
	_ "database/sql" // used in documentation of ErrNotFound.
)

// ErrDuplicate is an error returned by a repository
// in case of a unique constraint violation.
type ErrDuplicate struct {
	// Value is the duplicated field/value that is duplicated.
	// If this information can be extracted from db driver
	// implementation, it is recommended to be populated,
	// so the error can be more explicit.
	Value string
}

// Error implements an error.
// It returns "duplicate entry[ Value]".
func (e ErrDuplicate) Error() string {
	if e.Value != "" {
		return "duplicate entry " + e.Value
	}

	return "duplicate entry"
}

// ErrNotFound is an error returned when no rows were found.
// It replaces [sql.ErrNoRows].
type ErrNotFound struct {
	// Entity that was not found.
	Entity string
}

// Error implements an error.
// It returns "[Entity ]not found".
func (e ErrNotFound) Error() string {
	if e.Entity != "" {
		return e.Entity + " not found"
	}

	return "not found"
}
