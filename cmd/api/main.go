package main

import (
	"context"
	"os"

	"kuske/config"
	"kuske/internal/app"
	"kuske/internal/handler"
	"kuske/internal/repo"
	"kuske/internal/service"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	cfg := config.LoadAPI()

	db, err := sqlx.Connect("pgx", cfg.DatabaseURL)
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

	go taskSvc.StartAutoCleanup(context.Background())

	r := app.NewRouter(cfg, authHandler, taskHandler, internalHandler)

	log.Info().Str("addr", cfg.Addr).Msg("API service starting")
	if err := r.Run(cfg.Addr); err != nil {
		log.Fatal().Err(err).Msg("API service failed")
	}
}
