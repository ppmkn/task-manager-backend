package service

import (
	"context"
	"errors"
	"study/internal/models"
	"study/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo *repository.UserRepository
}

func NewAuthService(userRepo *repository.UserRepository) *AuthService {
	return &AuthService{userRepo: userRepo}
}

func (s *AuthService) Register(ctx context.Context, req models.RegisterRequest) (*models.User, error) {
	if req.Login == "" {
		return nil, errors.New("login is required")
	}

	if req.Name == "" {
		return nil, errors.New("name is required")
	}

	if req.Password == "" {
		return nil, errors.New("password is required")
	}

	if len(req.Login) < 6 || len(req.Login) > 18 {
		return nil, errors.New("login > 6 and < 18 characters")
	}

	if len(req.Password) < 6 || len(req.Password) > 18 {
		return nil, errors.New("password > 6 and < 18 characters")
	}

	existing, _ := s.userRepo.GetByLogin(ctx, req.Login)
	if existing != nil {
		return nil, errors.New("login already exists")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	user := &models.User{
		Name:     req.Name,
		Login:    req.Login,
		Password: string(hash),
		Role:     "user",
	}

	err = s.userRepo.Create(ctx, user)
	if err != nil {
		return nil, err
	}

	user.Password = ""

	return user, nil
}

func (s *AuthService) Login(ctx context.Context, req models.LoginRequest) (*models.User, error) {
	user, err := s.userRepo.GetByLogin(ctx, req.Login)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("invalid login or password")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		return nil, errors.New("invalid login or password")
	}

	user.Password = ""

	return user, nil
}