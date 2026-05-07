package service

import (
	"context"

	"com.example.myapp/lib/model"
	"com.example.myapp/lib/repository"
	"com.example.myapp/pkg/dto"
)

type (
	// UserLister defines operation to retrieve user(s).
	UserLister interface {
		// List returns the list of all users.
		List(ctx context.Context) ([]dto.User, error)
	}

	UserCreator interface {
		// Create creates a new user and returns the created user with its assigned ID.
		Create(ctx context.Context, user dto.User) (dto.User, error)
	}

	// defaultUserLister is the default implementation for the [UserLister] contract.
	defaultUserLister struct {
		repo repository.User
	}

	defaultUserCreator struct {
		repo repository.User
	}
)

// NewUserLister instantiates a new default user lister.
func NewUserLister(repo repository.User) UserLister {
	return defaultUserLister{
		repo: repo,
	}
}

// List ...see [UserLister] doc.
func (svc defaultUserLister) List(ctx context.Context) ([]dto.User, error) {
	entities, err := svc.repo.FindAll(ctx)
	if err != nil {
		return nil, err
	}
	DTOs := make([]dto.User, len(entities))
	for i, entity := range entities {
		DTOs[i] = entity.ToDTO()
	}

	return DTOs, nil
}

// NewUserCreator instantiates a new default user creator.
func NewUserCreator(repo repository.User) UserCreator {
	return defaultUserCreator{
		repo: repo,
	}
}

func (svc defaultUserCreator) Create(ctx context.Context, user dto.User) (dto.User, error) {
	entity := model.User{
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Email:     user.Email,
		Phone:     user.Phone,
	}

	if err := entity.Validate(); err != nil {
		return dto.User{}, err
	}

	entity, err := svc.repo.Create(ctx, entity)
	if err != nil {
		return dto.User{}, err
	}

	return entity.ToDTO(), nil
}
