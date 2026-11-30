package main

import (
	"os"
	"server/Internal/config"
	"server/Internal/lib/sl"
	midlLog "server/Internal/middlware/loger"
	"server/Internal/lib/handlers/metrics"

	"context"
	"log"
	"log/slog"
	postgresql "server/psql"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
)

const (
	envlocal = "local"
	envdev   = "dev"
	envprod  = "prod"
)

func main() {

	err := godotenv.Load()

	cfg := config.MustLoad()

	if err != nil {
		log.Fatalf("cannot load env: %s", err)
	}

	loger := setupLoger(cfg.Env)

	loger.Debug("Loger initialized", slog.String("env", cfg.Env))

	ctx, cansel := context.WithTimeout(context.Background(), cfg.DbTimeout)

	defer cansel()

	storage, err := postgresql.New(ctx, cfg.ConnectionString)
	if err != nil {
		loger.Error("failed to init storage", sl.Err(err))
		return
	}
	loger.Debug("Data base initializated", slog.String("env", cfg.Env))

	router := chi.NewRouter()

	mv := midlLog.New(loger)

	router.Use(middleware.Recoverer)
	router.Use(middleware.RequestID)

	router.Use(mv)

	router.HandleFunc("/metrics", metrics.Metrics(loger, storage))
}
func setupLoger(env string) *slog.Logger {
	var logger *slog.Logger
	switch env {
	case envlocal:
		logger = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	case envprod:
		logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	}
	return logger
}
