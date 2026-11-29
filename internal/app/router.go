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
		api.PATCH("/tasks/:id", taskHandler.Patch)
		api.DELETE("/tasks/:id", taskHandler.Delete)
		api.POST("/telegram/disconnect", authHandler.TelegramDisconnect)

		api.GET("/tasks/events", tasksEvents(middleware.GlobalBroadcaster))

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
			internal.PATCH("/tasks/:id", internalHandler.PatchTask)
			internal.DELETE("/tasks/:id", internalHandler.DeleteTask)

			internal.GET("/settings/registration", internalHandler.GetRegistrationSetting)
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

func tasksEvents(broadcaster *middleware.Broadcaster) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Content-Type", "text/event-stream")
		c.Header("Cache-Control", "no-cache, no-transform")
		c.Header("X-Accel-Buffering", "no")

		ch := make(chan string, 1)
		broadcaster.AddClient(ch)
		defer broadcaster.RemoveClient(ch)

		if err := writeSSE(c, "data: %s\n\n", `{"type":"connected"}`); err != nil {
			return
		}

		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-c.Request.Context().Done():
				return
			case msg, ok := <-ch:
				if !ok || writeSSE(c, "data: %s\n\n", msg) != nil {
					return
				}
			case <-ticker.C:
				if writeSSE(c, ": keep-alive\n\n") != nil {
					return
				}
			}
		}
	}
}

func writeSSE(c *gin.Context, format string, args ...any) error {
	if _, err := fmt.Fprintf(c.Writer, format, args...); err != nil {
		return err
	}
	c.Writer.Flush()
	return nil
}
