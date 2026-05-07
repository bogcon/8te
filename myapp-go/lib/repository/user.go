package repository

import (
	"context"

	"com.example.myapp/lib/model"
)

// User is the repository that handles storage operations of a [model.User].
type User interface {
	// FindAll returns a list of all users.
	// If no user is found it returns an empty list.
	// It can return misc storage error.
	FindAll(context.Context) ([]model.User, error)

	// Create creates a new user and returns the created user with its assigned ID.
	// It can return validation error if the user is not valid.
	// It can return misc storage error.
	Create(context.Context, model.User) (model.User, error)
}
