package service

import (
	"context"

	"github.com/google/uuid"

	"tranched/internal/model"
)

type UserRepository interface {
	GetByUsername(ctx context.Context, username string) (model.User, error)
}

type AuthService struct {
	users UserRepository
}

func NewAuthService(users UserRepository) *AuthService {
	return &AuthService{users: users}
}

func (s *AuthService) Authenticate(
	ctx context.Context,
	username, password string,
) (uuid.UUID, error) {

	user, err := s.users.GetByUsername(ctx, username)
	if err != nil {
		return uuid.Nil, ErrUnauthorized
	}

	if user.Password != password {
		// In production, I prefer this to make logged
		return uuid.Nil, ErrUnauthorized
	}

	return user.ID, nil
}
