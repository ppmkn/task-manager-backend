package service

import (
	"context"
	"errors"
	"study/internal/models"
	"study/internal/repository"
)

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) GetAll(ctx context.Context) ([]models.User, error) {
	users, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	return users, nil
}

func (s *UserService) GetByID(ctx context.Context, id string) (*models.User, error) {
	if id == "" {
		return nil, errors.New("id is required")
	}

	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, errors.New("user not found")
	}

	return user, nil
}

func (s *UserService) GetByLogin(ctx context.Context, login string) (*models.User, error) {
	if login == "" {
		return nil, errors.New("login is required")
	}

	user, err := s.repo.GetByLogin(ctx, login)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, errors.New("user not found")
	}

	user.Password = ""
	return user, nil
}

func (s *UserService) Create(ctx context.Context, user *models.User) error {
	if user.Login == "" {
		return errors.New("login is required")
	}

	if user.Name == "" {
		return errors.New("name is required")
	}

	if user.Password == "" {
		return errors.New("password is required")
	}

	if len(user.Login) < 6 || len(user.Login) > 18 {
		return errors.New("login > 6 and < 18 characters")
	}

	if len(user.Password) < 6 || len(user.Password) > 18 {
		return errors.New("password > 6 and < 18 characters")
	}

	if user.Role == "" {
		user.Role = "user"
	}

	existing, _ := s.repo.GetByLogin(ctx, user.Login)
	if existing != nil {
		return errors.New("login already exists")
	}

	err := s.repo.Create(ctx, user)
	if err != nil {
		return err
	}

	return nil
}

func (s *UserService) Update(ctx context.Context, id string, user *models.User) error {
	if id == "" {
		return errors.New("id is required")
	}

	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if existing == nil {
		return errors.New("user not found")
	}

	if user.Name != "" {
		existing.Name = user.Name
	}

	if user.Login != "" {
		if len(user.Login) < 6 || len(user.Login) > 18 {
			return errors.New("login > 6 and < 18 characters")
		}

		existingLogin, _ := s.repo.GetByLogin(ctx, user.Login)
		if existingLogin != nil && existingLogin.ID != id {
			return errors.New("login already taken")
		}

		existing.Login = user.Login
	}

	if user.Password != "" {
		if len(user.Password) < 6 || len(user.Password) > 18 {
			return errors.New("password > 6 and < 18 characters")
		}

		existing.Password = user.Password
	}

	if user.Role != "" {
		existing.Role = user.Role
	}

	err = s.repo.Update(ctx, id, existing)
	if err != nil {
		return err
	}

	return nil
}

func (s *UserService) Delete(ctx context.Context, id string) error {
	if id == "" {
		return errors.New("id is required")
	}

	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if existing == nil {
		return errors.New("user not found")
	}

	err = s.repo.Delete(ctx, id)
	if err != nil {
		return err
	}

	return nil
}
