package repository

import (
	"context"
	"database/sql"

	"tranched/internal/model"
)

type UserPostgresRepository struct {
	postgresRepo
}

func NewUserPostgresRepository(db *sql.DB) *UserPostgresRepository {
	return &UserPostgresRepository{
		postgresRepo: postgresRepo{db: db},
	}
}

func (r *UserPostgresRepository) GetByUsername(
	ctx context.Context,
	username string,
) (model.User, error) {

	var u model.User

	err := r.db.QueryRowContext(
		ctx,
		`SELECT id, username, password FROM users WHERE username = $1`,
		username,
	).Scan(&u.ID, &u.Username, &u.Password)

	if err != nil {
		return model.User{}, err
	}

	return u, nil
}
