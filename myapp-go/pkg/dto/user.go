package dto

// User stores a user's information.
type User struct {
	// ID is the primary key for the user.
	ID uint `json:"id"`
	// FirstName is the first name of the user.
	FirstName string `json:"firstName"`
	// LastName is the last name of the user.
	LastName string `json:"lastName"`
	// Email is the contact email address.
	Email string `json:"email,omitempty"`
	// Phone is the contact telephone number.
	Phone *string `json:"telephone,omitempty"`
}
