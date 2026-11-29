package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"kuske/config"
	"kuske/internal/app"
	"kuske/internal/handler"
	"kuske/internal/repo"
	"kuske/internal/service"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg := config.LoadAPI()

	db, err := repo.OpenPostgres(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to database")
	}
	defer db.Close()
	log.Info().Msg("Database connected")

	userRepo := repo.NewUserPostgres(db)
	userSvc := service.NewUserService(userRepo)

	taskRepo := repo.NewTaskPostgres(db)
	taskSvc := service.NewTaskService(taskRepo)
	taskHandler := handler.NewTaskHandler(taskSvc)

	settingsRepo := repo.NewAppSettingsPostgres(db)
	settingsSvc := service.NewAppSettingsService(settingsRepo)
	authHandler := handler.NewAuthHandler(userSvc, settingsSvc, cfg.JWTSecret)
	internalHandler := handler.NewInternalHandler(userRepo, taskRepo, taskSvc, settingsSvc)

	go taskSvc.StartAutoCleanup(ctx)

	r := app.NewRouter(cfg, authHandler, taskHandler, internalHandler)

	log.Info().Str("addr", cfg.Addr).Msg("API service starting")
	if err := app.RunHTTPServer(ctx, cfg.Addr, r); err != nil {
		log.Error().Err(err).Msg("API service failed")
	}
}
