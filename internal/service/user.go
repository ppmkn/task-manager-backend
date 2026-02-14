package service

import (
	"context"
	"errors"

	"github.com/ppmkn/task-manager-backend/internal/constants"
	"github.com/ppmkn/task-manager-backend/internal/models"
	"github.com/ppmkn/task-manager-backend/internal/repository"

	"golang.org/x/crypto/bcrypt"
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
		return nil, constants.ErrIDRequired
	}

	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, constants.ErrUserNotFound
	}

	return user, nil
}

func (s *UserService) GetByLogin(ctx context.Context, login string) (*models.User, error) {
	if login == "" {
		return nil, constants.ErrLoginRequired
	}

	user, err := s.repo.GetByLogin(ctx, login)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, constants.ErrUserNotFound
	}

	user.Password = ""
	return user, nil
}

func (s *UserService) Create(ctx context.Context, user *models.User) error {
	if user.Login == "" {
		return constants.ErrLoginRequired
	}

	if user.Name == "" {
		return errors.New(constants.MsgNameRequired)
	}

	if user.Password == "" {
		return errors.New(constants.MsgPasswordRequired)
	}

	if len(user.Login) < 6 || len(user.Login) > 18 {
		return errors.New(constants.MsgLoginLength)
	}

	if len(user.Password) < 6 || len(user.Password) > 18 {
		return errors.New(constants.MsgPassLength)
	}

	if user.Role == "" {
		user.Role = "user"
	}

	existing, err := s.repo.GetByLogin(ctx, user.Login)
	if err != nil {
		return err
	}
	if existing != nil {
		return constants.ErrLoginExists
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("failed to hash password")
	}
	user.Password = string(hash)

	err = s.repo.Create(ctx, user)
	if err != nil {
		return err
	}

	return nil
}

func (s *UserService) Update(ctx context.Context, id string, user *models.User) error {
	if id == "" {
		return constants.ErrIDRequired
	}

	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if existing == nil {
		return constants.ErrUserNotFound
	}

	if user.Name != "" {
		existing.Name = user.Name
	}

	if user.Login != "" {
		if len(user.Login) < 6 || len(user.Login) > 18 {
			return errors.New(constants.MsgLoginLength)
		}

		existingLogin, err := s.repo.GetByLogin(ctx, user.Login)
		if err != nil {
			return err
		}
		if existingLogin != nil && existingLogin.ID != id {
			return constants.ErrLoginTaken
		}

		existing.Login = user.Login
	}

	if user.Password != "" {
		if len(user.Password) < 6 || len(user.Password) > 18 {
			return errors.New(constants.MsgPassLength)
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
		if err != nil {
			return errors.New("failed to hash password")
		}
		existing.Password = string(hash)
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
		return constants.ErrIDRequired
	}

	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if existing == nil {
		return constants.ErrUserNotFound
	}

	err = s.repo.Delete(ctx, id)
	if err != nil {
		return err
	}

	return nil
}
