package app

import (
	"fmt"
	"os"
	"time"

	"kuske/config"
	"kuske/internal/handler"
	"kuske/internal/handler/middleware"

	"github.com/gin-gonic/gin"
)

func NewRouter(cfg *config.Config, authHandler *handler.AuthHandler, taskHandler *handler.TaskHandler, internalHandler *handler.InternalHandler) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(gin.Logger())

	api := r.Group("/api")
	api.Use(middleware.RequireAuth(cfg.JWTSecret))
	{
		api.GET("/me", authHandler.Me)
		api.GET("/tasks", taskHandler.List)
		api.POST("/tasks", taskHandler.Create)
		api.PUT("/tasks/:id", taskHandler.Update)
		api.DELETE("/tasks/:id", taskHandler.Delete)
		api.POST("/telegram/disconnect", authHandler.TelegramDisconnect)

		api.GET("/tasks/events", tasksEvents)

		api.GET("/telegram/link", func(c *gin.Context) {
			c.Set("botUsername", cfg.BotUsername)
			authHandler.TelegramLink(c)
		})

		api.POST("/telegram/link", func(c *gin.Context) {
			c.Set("botUsername", cfg.BotUsername)
			authHandler.TelegramLink(c)
		})
	}

	auth := r.Group("/api/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
		auth.POST("/logout", authHandler.Logout)
	}

	if internalHandler != nil {
		internal := r.Group("/internal")
		internal.Use(middleware.RequireInternalToken(cfg.InternalToken))
		{
			internal.GET("/users/telegram-chat/:chat_id", internalHandler.GetUserByTelegramChatID)
			internal.GET("/users/telegram-token/:token", internalHandler.GetUserByTelegramToken)
			internal.PUT("/users/:id/telegram-chat", internalHandler.SaveTelegramChatID)

			internal.GET("/tasks/user/:user_id", internalHandler.ListTasks)
			internal.POST("/tasks/user/:user_id", internalHandler.CreateTask)
			internal.GET("/tasks/:id", internalHandler.GetTask)
			internal.PUT("/tasks/:id", internalHandler.UpdateTask)
			internal.DELETE("/tasks/:id", internalHandler.DeleteTask)

			internal.GET("/settings/registration", internalHandler.GetRegistrationSetting)
			internal.PUT("/settings/registration", internalHandler.SetRegistrationSetting)
			internal.POST("/settings/registration/toggle", internalHandler.ToggleRegistrationSetting)
		}
	}

	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	r.NoRoute(func(c *gin.Context) {
		filePath := "./static" + c.Request.URL.Path
		if _, err := os.Stat(filePath); err == nil {
			c.File(filePath)
			return
		}
		c.File("./static/schedule.html")
	})

	return r
}

func tasksEvents(c *gin.Context) {
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Access-Control-Allow-Origin", "*")

	ch := make(chan string, 1)
	middleware.GlobalBroadcaster.AddClient(ch)
	defer middleware.GlobalBroadcaster.RemoveClient(ch)

	fmt.Fprintf(c.Writer, "data: %s\n\n", `{"type":"connected"}`)
	c.Writer.Flush()

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case msg := <-ch:
			fmt.Fprintf(c.Writer, "data: %s\n\n", msg)
			c.Writer.Flush()
		case <-ticker.C:
			fmt.Fprintf(c.Writer, ": keep-alive\n\n")
			c.Writer.Flush()
		case <-c.Request.Context().Done():
			return
		}
	}
}
