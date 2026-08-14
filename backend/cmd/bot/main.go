package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/Madoha/gulder.kz/backend/internal/bot"
	"github.com/Madoha/gulder.kz/backend/internal/common/config"
	"github.com/Madoha/gulder.kz/backend/internal/common/database"
	"github.com/Madoha/gulder.kz/backend/internal/common/logger"
	"github.com/Madoha/gulder.kz/backend/internal/telegram"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "fatal: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log := buildLogger(cfg)
	slog.SetDefault(log)

	// Without a bot token there is nothing to poll; the API still enqueues
	// outbox events, so this container can sit idle until configured.
	if cfg.Telegram.BotToken == "" {
		log.Warn("TELEGRAM_BOT_TOKEN is empty; bot has nothing to poll, exiting")
		return nil
	}
	if cfg.Bot.InternalToken == "" {
		log.Warn("BOT_INTERNAL_TOKEN is empty; button presses will be rejected by the API")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := database.NewPool(ctx, cfg.Database, log)
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer pool.Close()

	store := database.NewStore(pool)
	client := telegram.NewClient(cfg.Telegram.BotToken, cfg.Telegram.Timeout)

	worker := bot.NewWorker(store, client, log, cfg.Bot)
	tgBot := bot.NewBot(client, store, log, cfg.Bot)

	// The Postgres LISTEN side runs on its own connection; the worker drain
	// and the Telegram long-poll run until the process is told to stop.
	go bot.Listen(ctx, pool, log, worker.Wake())
	go worker.Run(ctx)

	errCh := make(chan error, 1)
	go func() {
		if err := tgBot.Run(ctx); err != nil && !errors.Is(err, context.Canceled) && ctx.Err() == nil {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		log.Info("shutdown signal received")
		return nil
	}
}

func buildLogger(cfg *config.Config) *slog.Logger {
	format := logger.FormatJSON
	addSource := false

	if !cfg.App.Env.IsProduction() {
		format = logger.FormatText
		addSource = true
	}

	return logger.New(logger.Options{
		Level:     logger.ParseLevel(os.Getenv("LOG_LEVEL")),
		Format:    format,
		AddSource: addSource,
	})
}
