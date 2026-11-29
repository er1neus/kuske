package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"kuske/config"
	"kuske/internal/client"
	"kuske/internal/telegram"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	cfg := config.LoadBot()
	apiClient := client.New(cfg.APIBaseURL, cfg.InternalToken)

	bot, err := telegram.NewBot(
		cfg.TelegramToken,
		apiClient.UserRepository(),
		apiClient.TaskRepository(),
		apiClient.TaskService(),
		apiClient.AppSettingsService(),
		cfg.AdminChatID,
	)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to start Telegram bot")
	}

	log.Info().Str("api_base_url", cfg.APIBaseURL).Msg("Telegram bot starting")
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	bot.Start(ctx)
}
