package handler

import (
	"net/http"
	"time"

	"kuske/internal/port"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/rs/zerolog/log"
)

type AuthHandler struct {
	userSvc     port.UserService
	settingsSvc port.AppSettingsService
	jwtSecret   string
}

func NewAuthHandler(userSvc port.UserService, settingsSvc port.AppSettingsService, jwtSecret string) *AuthHandler {
	return &AuthHandler{userSvc: userSvc, settingsSvc: settingsSvc, jwtSecret: jwtSecret}
}

type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Email    string `json:"email" binding:"required,email"`
	Phone    string `json:"phone"`
	Password string `json:"password" binding:"required,min=6"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	if h.settingsSvc != nil {
		enabled, err := h.settingsSvc.IsRegistrationEnabled(c.Request.Context())
		if err != nil {
			log.Error().Err(err).Msg("Registration settings check failed")
			c.JSON(http.StatusInternalServerError, gin.H{"error": "registration check failed"})
			return
		}
		if !enabled {
			c.JSON(http.StatusForbidden, gin.H{"error": "registration is disabled"})
			return
		}
	}

	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.userSvc.Register(c.Request.Context(),
		req.Username, req.Email, req.Phone, req.Password)
	if err != nil {
		log.Error().Err(err).Msg("Register failed")
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, user)
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.userSvc.Login(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id":  user.ID,
		"username": user.Username,
		"exp":      time.Now().Add(30 * 24 * time.Hour).Unix(),
	})
	tokenStr, err := token.SignedString([]byte(h.jwtSecret))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "token generation failed"})
		return
	}

	c.SetCookie("token", tokenStr, 30*20*3600, "/", "", false, true)
	c.JSON(http.StatusOK, user)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	c.SetCookie("token", "", -1, "/", "", false, true)
	c.JSON(http.StatusOK, gin.H{"status": "logged out"})
}

func (h *AuthHandler) Me(c *gin.Context) {
	userID := c.MustGet("userID").(float64)
	user, err := h.userSvc.GetByID(c.Request.Context(), int64(userID))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not found"})
		return
	}
	c.JSON(http.StatusOK, user)
}

func (h *AuthHandler) TelegramLink(c *gin.Context) {
	userID := int64(c.MustGet("userID").(float64))
	botUsername := c.GetString("botUsername")

	url, err := h.userSvc.GenerateTelegramLink(c.Request.Context(), userID, botUsername)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate link"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"url": url})
}

func (h *AuthHandler) TelegramDisconnect(c *gin.Context) {
	userID := int64(c.MustGet("userID").(float64))

	if err := h.userSvc.ClearTelegramChatID(c.Request.Context(), userID); err != nil {
		log.Error().Err(err).Int64("user_id", userID).Msg("TelegramDisconnect failed")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to disconnect telegram"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "disconnected"})
}
