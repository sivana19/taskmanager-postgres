package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/sivana19/taskmanager-postgres/internal/domain"
	"github.com/sivana19/taskmanager-postgres/internal/infrastructure/auth"
)

type UserUsecase struct {
	repo domain.UserRepository
	jwt  *auth.JWTManager
}

func NewUserUsecase(repo domain.UserRepository, jwt *auth.JWTManager) *UserUsecase {
	return &UserUsecase{repo: repo, jwt: jwt}
}

func (uc *UserUsecase) Register(ctx context.Context, username, password string) (*domain.User, error) {
	if username == "" || len(password) < 8 {
		return nil, errors.New("username required and password must be at least 8 characters")
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}
	u := &domain.User{
		Username:     username,
		PasswordHash: hash,
		Role:         domain.RoleUser,
	}
	if err := uc.repo.Create(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

// Login returns a signed JWT on success.
func (uc *UserUsecase) Login(ctx context.Context, username, password string) (string, error) {
	u, err := uc.repo.GetByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return "", domain.ErrInvalidCredential
		}
		return "", err
	}
	if !auth.CheckPassword(u.PasswordHash, password) {
		return "", domain.ErrInvalidCredential
	}
	return uc.jwt.Generate(u.ID, u.Role)
}
