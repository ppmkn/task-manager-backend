package service

import (
	"errors"
	"os"
	"strconv"
	"time"

	"github.com/ppmkn/task-manager-backend/internal/models"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type JWTService struct {
	secret     string
	accessExp  time.Duration
	refreshExp time.Duration
}

func NewJWTService() *JWTService {
	accessExp, _ := strconv.Atoi(os.Getenv("JWT_ACCESS_EXP"))
	if accessExp <= 0 {
		accessExp = 15 // 15 min
	}
	refreshExp, _ := strconv.Atoi(os.Getenv("JWT_REFRESH_EXP"))
	if refreshExp <= 0 {
		refreshExp = 24 * 7 // 7 days
	}

	return &JWTService{
		secret:     os.Getenv("JWT_SECRET"),
		accessExp:  time.Duration(accessExp) * time.Minute,
		refreshExp: time.Duration(refreshExp) * time.Hour,
	}
}

func (s *JWTService) GenerateAccessToken(user *models.User) (string, int64, error) {
	claims := models.Claims{
		UserID: user.ID,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.accessExp)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString([]byte(s.secret))
	return signedToken, int64(s.accessExp.Seconds()), err
}

func (s *JWTService) GenerateRefreshToken() (string, time.Time) {
	return uuid.New().String(), time.Now().Add(s.refreshExp)
}

func (s *JWTService) ParseToken(tokenStr string) (*models.Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &models.Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.secret), nil
	})

	if err != nil || !token.Valid {
		return nil, errors.New("invalid token")
	}

	claims, ok := token.Claims.(*models.Claims)
	if !ok {
		return nil, errors.New("invalid claims")
	}

	return claims, nil
}
