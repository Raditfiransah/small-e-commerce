package service

import (
	"context"
	"errors"
	"fmt"
	"github.com/Raditfiransah/orderflow/user-service/internal/model"
	"github.com/Raditfiransah/orderflow/user-service/internal/repository"
	"golang.org/x/crypto/bcrypt"
	"strings"
)

var ErrInvalidInput = errors.New("invalid input")

type UserService struct{ repo *repository.UserRepository }

func NewUserService(repo *repository.UserRepository) *UserService { return &UserService{repo: repo} }

func (s *UserService) Create(ctx context.Context, req model.CreateUserRequest, allowPrivileged bool) (model.User, error) {
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if req.Email == "" || !strings.Contains(req.Email, "@") || req.Name == "" || len(req.Password) < 8 {
		return model.User{}, fmt.Errorf("%w: valid email, name, and password of at least 8 characters are required", ErrInvalidInput)
	}
	if req.Role == "" {
		req.Role = model.RoleCustomer
	}
	if req.Role != model.RoleCustomer && (!allowPrivileged || (req.Role != model.RoleAdmin && req.Role != model.RoleSuperAdmin)) {
		return model.User{}, fmt.Errorf("%w: invalid role", ErrInvalidInput)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return model.User{}, err
	}
	return s.repo.Create(ctx, model.User{Email: req.Email, Name: req.Name, Role: req.Role}, string(hash))
}

func (s *UserService) Get(ctx context.Context, id string) (model.User, error) {
	return s.repo.Get(ctx, id)
}
func (s *UserService) Credentials(ctx context.Context, email string) (model.Credentials, error) {
	return s.repo.CredentialsByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
}
func (s *UserService) CredentialsByID(ctx context.Context, id string) (model.Credentials, error) {
	return s.repo.CredentialsByID(ctx, id)
}
