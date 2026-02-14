package constants

import "errors"

var (
	ErrIDRequired    = errors.New("id is required")
	ErrLoginRequired = errors.New("login is required")
	ErrUserNotFound  = errors.New("user not found")
	ErrLoginExists   = errors.New("login already exists")
	ErrLoginTaken    = errors.New("login already taken")
)

const (
	// Валидация (user / auth)
	MsgLoginLength      = "login > 6 and < 18 characters"
	MsgPassLength       = "password > 6 and < 18 characters"
	MsgNameRequired     = "name is required"
	MsgPasswordRequired = "password is required"

	// Ответы API
	MsgInvalidRequestBody   = "invalid request body"
	MsgRefreshTokenRequired = "refresh token required"
	MsgLoggedOut            = "logged out"
	MsgLoggedOutAll         = "logged out from all devices"
	MsgUnauthorized         = "unauthorized"
	MsgNoToken              = "no token"
	MsgInvalidTokenFormat   = "invalid token format"
	MsgInvalidLoginOrPassword = "invalid login or password"
	MsgInvalidRefreshToken  = "invalid refresh token"
	MsgTokenNotFound        = "token not found"
	MsgFailedToHashPassword = "failed to hash password"

	// Cookie и токены
	CookieRefreshToken       = "refresh_token"
	RefreshCookieMaxAgeSec   = 7 * 24 * 60 * 60
	TokenTypeBearer = "Bearer"

	// Роль по умолчанию
	DefaultRole = "user"

	// Ключи в gin.Context (middleware)
	ContextKeyUserID  = "user_id"
	ContextKeyUserRole = "user_role"
)
