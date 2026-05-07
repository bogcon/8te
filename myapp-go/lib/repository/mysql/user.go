package mysql

import (
	"context"

	"github.com/actforgood/xerr"

	"com.example.myapp/lib/model"
	"com.example.myapp/lib/repository"
)

// user is the default MySQL implementation for [repository.User].
type user struct {
	db repository.DB
}

// NewUser instantiates a new user repository.
func NewUser(db repository.DB) repository.User {
	return user{db: db}
}

// FindAll ...see [repository.User] doc.
func (repo user) FindAll(ctx context.Context) ([]model.User, error) {
	const query = `SELECT id, first_name, last_name, email, telephone FROM user`

	rows, err := repo.db.Read().QueryContext(ctx, query)
	if err != nil {
		return nil, xerr.Wrap(err, "could not query users")
	}
	defer rows.Close()
	entities := make([]model.User, 0)
	for rows.Next() {
		entity := model.User{}
		if err := rows.Scan(
			&entity.ID,
			&entity.FirstName,
			&entity.LastName,
			&entity.Email,
			&entity.Phone,
		); err != nil {
			return nil, xerr.Wrap(err, "could not query user row")
		}
		entities = append(entities, entity)
	}
	if err := rows.Err(); err != nil {
		return nil, xerr.Wrap(err, "could not scan users")
	}

	return entities, nil
}

// Create ...see [repository.User] doc.
func (repo user) Create(ctx context.Context, user model.User) (model.User, error) {
	const query = `INSERT INTO user (first_name, last_name, email, telephone) VALUES (?, ?, ?, ?)`

	result, err := repo.db.Write().ExecContext(ctx, query, user.FirstName, user.LastName, user.Email, user.Phone)
	if err != nil {
		return model.User{}, xerr.Wrap(toDuplicateError(err), "could not create user")
	}

	id, err := result.LastInsertId()
	if err != nil {
		return model.User{}, xerr.Wrap(err, "could not retrieve last insert ID")
	}

	user.ID = uint(id)

	return user, nil
}
