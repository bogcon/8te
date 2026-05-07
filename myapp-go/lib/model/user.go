package model

import (
	"com.example.myapp/pkg/dto"
)

// ErrValidation indicates that the model is not valid.
type ErrValidation struct {
	Msg string
}

// Error implements the error interface.
func (e ErrValidation) Error() string {
	return e.Msg
}

// User stores a user's information.
type User struct {
	// ID is the primary key for the user.
	ID uint
	// FirstName is the first name of the user.
	FirstName string
	// LastName is the last name of the user.
	LastName string
	// Email is the contact email address.
	Email string
	// Phone is the contact telephone number.
	Phone *string
}

// ToDTO converts model to DTO.
func (model User) ToDTO() dto.User {
	user := dto.User{
		ID:        model.ID,
		FirstName: model.FirstName,
		LastName:  model.LastName,
		Email:     model.Email,
		Phone:     model.Phone,
	}

	return user
}

func (model User) Validate() error {
	if model.FirstName == "" {
		return ErrValidation{Msg: "first name is required"}
	}
	if model.LastName == "" {
		return ErrValidation{Msg: "last name is required"}
	}
	if model.Email == "" {
		return ErrValidation{Msg: "email is required"}
	}
	// TODO: validate email format against regex

	return nil
}
