package handlers

import (
	"net/http"

	"github.com/ppmkn/task-manager-backend/internal/constants"
	"github.com/ppmkn/task-manager-backend/internal/models"
	"github.com/ppmkn/task-manager-backend/internal/service"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	service *service.AuthService
}

func NewAuthHandler(service *service.AuthService) *AuthHandler {
	return &AuthHandler{service: service}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req models.RegisterRequest

	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": constants.MsgInvalidRequestBody})
		return
	}

	tokens, err := h.service.Register(c.Request.Context(), req, c.ClientIP(), c.Request.UserAgent())
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	setRefreshTokenCookie(c, tokens.RefreshToken)
	c.JSON(http.StatusCreated, tokens)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest

	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": constants.MsgInvalidRequestBody})
		return
	}

	tokens, err := h.service.Login(c.Request.Context(), req, c.ClientIP(), c.Request.UserAgent())
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	setRefreshTokenCookie(c, tokens.RefreshToken)
	c.JSON(http.StatusOK, tokens)
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	refreshToken, _ := c.Cookie(constants.CookieRefreshToken)

	var req models.RefreshRequest
	if refreshToken == "" {
		err := c.ShouldBindJSON(&req)
		if err != nil || req.RefreshToken == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": constants.MsgRefreshTokenRequired})
			return
		}

		refreshToken = req.RefreshToken
	}

	tokens, err := h.service.Refresh(c.Request.Context(), refreshToken, c.ClientIP(), c.Request.UserAgent())
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	setRefreshTokenCookie(c, tokens.RefreshToken)
	c.JSON(http.StatusOK, tokens)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	refreshToken, _ := c.Cookie(constants.CookieRefreshToken)

	var req models.RefreshRequest

	if refreshToken == "" {
		err := c.ShouldBindJSON(&req)
		if err != nil || req.RefreshToken == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": constants.MsgRefreshTokenRequired})
			return
		}

		refreshToken = req.RefreshToken
	}

	err := h.service.Logout(c.Request.Context(), refreshToken)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.SetCookie(constants.CookieRefreshToken, "", -1, "/", "", false, true)
	c.JSON(http.StatusOK, gin.H{"message": constants.MsgLoggedOut})
}

func (h *AuthHandler) LogoutAll(c *gin.Context) {
	userID := c.GetString(constants.ContextKeyUserID)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": constants.MsgUnauthorized})
		return
	}

	if err := h.service.LogoutAll(c.Request.Context(), userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.SetCookie(constants.CookieRefreshToken, "", -1, "/", "", false, true)
	c.JSON(http.StatusOK, gin.H{"message": constants.MsgLoggedOutAll})
}

func setRefreshTokenCookie(c *gin.Context, token string) {
	c.SetCookie(constants.CookieRefreshToken, token, constants.RefreshCookieMaxAgeSec, "/", "", false, true)
}
