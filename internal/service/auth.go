package service

import (
	"context"
	"errors"
	"time"

	"github.com/ppmkn/task-manager-backend/internal/constants"
	"github.com/ppmkn/task-manager-backend/internal/models"
	"github.com/ppmkn/task-manager-backend/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo  *repository.UserRepository
	tokenRepo *repository.TokenRepository
	jwt       *JWTService
}

func NewAuthService(userRepo *repository.UserRepository, tokenRepo *repository.TokenRepository, jwt *JWTService) *AuthService {
	return &AuthService{
		userRepo:  userRepo,
		tokenRepo: tokenRepo,
		jwt:       jwt,
	}
}

func (s *AuthService) generateTokens(ctx context.Context, user *models.User, ip, userAgent string) (*models.TokenResponse, error) {
	accessToken, expiresIn, err := s.jwt.GenerateAccessToken(user)
	if err != nil {
		return nil, err
	}

	refreshTokenStr, expiresAt := s.jwt.GenerateRefreshToken()
	refreshToken := &models.RefreshToken{
		UserID:    user.ID,
		Token:     refreshTokenStr,
		ExpiresAt: expiresAt,
		CreatedAt: time.Now(),
		IP:        ip,
		UserAgent: userAgent,
	}

	err = s.tokenRepo.Create(ctx, refreshToken)
	if err != nil {
		return nil, err
	}

	return &models.TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshTokenStr,
		TokenType:    constants.TokenTypeBearer,
		ExpiresIn:    expiresIn,
	}, nil
}

func (s *AuthService) Register(ctx context.Context, req models.RegisterRequest, ip, userAgent string) (*models.TokenResponse, error) {
	if req.Login == "" {
		return nil, constants.ErrLoginRequired
	}

	if req.Name == "" {
		return nil, errors.New(constants.MsgNameRequired)
	}

	if req.Password == "" {
		return nil, errors.New(constants.MsgPasswordRequired)
	}

	if len(req.Login) < 6 || len(req.Login) > 18 {
		return nil, errors.New(constants.MsgLoginLength)
	}

	if len(req.Password) < 6 || len(req.Password) > 18 {
		return nil, errors.New(constants.MsgPassLength)
	}

	existing, err := s.userRepo.GetByLogin(ctx, req.Login)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, constants.ErrLoginExists
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New(constants.MsgFailedToHashPassword)
	}

	user := &models.User{
		Name:     req.Name,
		Login:    req.Login,
		Password: string(hash),
		Role:     constants.DefaultRole,
	}

	err = s.userRepo.Create(ctx, user)
	if err != nil {
		return nil, err
	}

	user.Password = ""

	return s.generateTokens(ctx, user, ip, userAgent)
}

func (s *AuthService) Login(ctx context.Context, req models.LoginRequest, ip, userAgent string) (*models.TokenResponse, error) {
	user, err := s.userRepo.GetByLogin(ctx, req.Login)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New(constants.MsgInvalidLoginOrPassword)
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		return nil, errors.New(constants.MsgInvalidLoginOrPassword)
	}

	user.Password = ""

	return s.generateTokens(ctx, user, ip, userAgent)
}

func (s *AuthService) Refresh(ctx context.Context, refreshTokenStr, ip, userAgent string) (*models.TokenResponse, error) {
	stored, err := s.tokenRepo.GetByToken(ctx, refreshTokenStr)
	if err != nil || stored == nil || stored.ExpiresAt.Before(time.Now()) {
		return nil, errors.New(constants.MsgInvalidRefreshToken)
	}

	s.tokenRepo.Delete(ctx, stored.ID)

	user, err := s.userRepo.GetByID(ctx, stored.UserID)
	if err != nil || user == nil {
		return nil, constants.ErrUserNotFound
	}

	return s.generateTokens(ctx, user, ip, userAgent)
}

func (s *AuthService) Logout(ctx context.Context, refreshTokenStr string) error {
	token, err := s.tokenRepo.GetByToken(ctx, refreshTokenStr)
	if err != nil || token == nil {
		return errors.New(constants.MsgTokenNotFound)
	}

	return s.tokenRepo.Delete(ctx, token.ID)
}

func (s *AuthService) LogoutAll(ctx context.Context, userID string) error {
	return s.tokenRepo.DeleteAllByUserID(ctx, userID)
}
