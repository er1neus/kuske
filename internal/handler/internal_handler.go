package handler

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"kuske/internal/domain"
	"kuske/internal/handler/middleware"
	"kuske/internal/port"

	"github.com/gin-gonic/gin"
)

type InternalHandler struct {
	userRepo    port.UserRepository
	taskRepo    port.TaskRepository
	taskSvc     port.TaskService
	settingsSvc port.AppSettingsService
}

func NewInternalHandler(userRepo port.UserRepository, taskRepo port.TaskRepository, taskSvc port.TaskService, settingsSvc port.AppSettingsService) *InternalHandler {
	return &InternalHandler{
		userRepo:    userRepo,
		taskRepo:    taskRepo,
		taskSvc:     taskSvc,
		settingsSvc: settingsSvc,
	}
}

type internalUserResponse struct {
	ID               int64      `json:"id"`
	Username         string     `json:"username"`
	Email            string     `json:"email"`
	Phone            string     `json:"phone"`
	TelegramChatID   *int64     `json:"telegram_chat_id"`
	TelegramToken    *string    `json:"telegram_token"`
	TelegramTokenExp *time.Time `json:"telegram_token_exp"`
	CreatedAt        time.Time  `json:"created_at"`
}

type saveTelegramChatRequest struct {
	ChatID int64 `json:"chat_id" binding:"required"`
}

type registrationSettingResponse struct {
	Enabled bool `json:"enabled"`
}

func newInternalUserResponse(user *domain.User) internalUserResponse {
	return internalUserResponse{
		ID:               user.ID,
		Username:         user.Username,
		Email:            user.Email,
		Phone:            user.Phone,
		TelegramChatID:   user.TelegramChatID,
		TelegramToken:    user.TelegramToken,
		TelegramTokenExp: user.TelegramTokenExp,
		CreatedAt:        user.CreatedAt,
	}
}

func (h *InternalHandler) GetUserByTelegramChatID(c *gin.Context) {
	chatID, err := strconv.ParseInt(c.Param("chat_id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid chat_id"})
		return
	}

	user, err := h.userRepo.GetByTelegramChatID(c.Request.Context(), chatID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	c.JSON(http.StatusOK, newInternalUserResponse(user))
}

func (h *InternalHandler) GetUserByTelegramToken(c *gin.Context) {
	user, err := h.userRepo.GetByTelegramToken(c.Request.Context(), c.Param("token"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	c.JSON(http.StatusOK, newInternalUserResponse(user))
}

func (h *InternalHandler) SaveTelegramChatID(c *gin.Context) {
	userID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	var req saveTelegramChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.userRepo.SaveTelegramChatID(c.Request.Context(), userID, req.ChatID); err != nil {
		if errors.Is(err, port.ErrTelegramChatIDAlreadyInUse) {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *InternalHandler) ListTasks(c *gin.Context) {
	userID, err := strconv.ParseInt(c.Param("user_id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	tasks, err := h.taskSvc.List(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, tasks)
}

func (h *InternalHandler) GetTask(c *gin.Context) {
	id, userID, ok := parseTaskRouteParams(c)
	if !ok {
		return
	}

	task, err := h.taskRepo.GetByID(c.Request.Context(), id, userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	}

	c.JSON(http.StatusOK, task)
}

func (h *InternalHandler) CreateTask(c *gin.Context) {
	userID, err := strconv.ParseInt(c.Param("user_id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	var req port.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	task, err := h.taskSvc.Create(c.Request.Context(), userID, req)
	if err != nil {
		if errors.Is(err, port.ErrInvalidTask) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	middleware.GlobalBroadcaster.SendUpdate()
	c.JSON(http.StatusCreated, task)
}

func (h *InternalHandler) UpdateTask(c *gin.Context) {
	id, userID, ok := parseTaskRouteParams(c)
	if !ok {
		return
	}

	var req port.UpdateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	req.ID = id

	task, err := h.taskSvc.Update(c.Request.Context(), userID, req)
	if err != nil {
		if errors.Is(err, port.ErrInvalidTask) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	middleware.GlobalBroadcaster.SendUpdate()
	c.JSON(http.StatusOK, task)
}

func (h *InternalHandler) PatchTask(c *gin.Context) {
	id, userID, ok := parseTaskRouteParams(c)
	if !ok {
		return
	}

	var req port.PatchTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	task, err := h.taskSvc.Patch(c.Request.Context(), userID, id, req)
	if err != nil {
		if errors.Is(err, port.ErrInvalidTask) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	middleware.GlobalBroadcaster.SendUpdate()
	c.JSON(http.StatusOK, task)
}

func (h *InternalHandler) DeleteTask(c *gin.Context) {
	id, userID, ok := parseTaskRouteParams(c)
	if !ok {
		return
	}

	if err := h.taskSvc.Delete(c.Request.Context(), id, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	middleware.GlobalBroadcaster.SendUpdate()
	c.JSON(http.StatusOK, gin.H{"status": "deleted"})
}

func (h *InternalHandler) GetRegistrationSetting(c *gin.Context) {
	if h.settingsSvc == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "settings service unavailable"})
		return
	}

	enabled, err := h.settingsSvc.IsRegistrationEnabled(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, registrationSettingResponse{Enabled: enabled})
}

func (h *InternalHandler) ToggleRegistrationSetting(c *gin.Context) {
	if h.settingsSvc == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "settings service unavailable"})
		return
	}

	enabled, err := h.settingsSvc.ToggleRegistrationEnabled(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, registrationSettingResponse{Enabled: enabled})
}

func parseTaskRouteParams(c *gin.Context) (int64, int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task id"})
		return 0, 0, false
	}

	userID, err := strconv.ParseInt(c.Query("user_id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user_id"})
		return 0, 0, false
	}

	return id, userID, true
}
