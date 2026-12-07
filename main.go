package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"

	"server/Internal/config"
	"server/Internal/lib/handlers/invoice"
	"server/Internal/lib/handlers/metrics"
	"server/Internal/lib/sl"
	midlLog "server/Internal/middlware/loger"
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
	if err := godotenv.Load(); err != nil {
		log.Fatalf("cannot load env: %s", err)
	}

	cfg := config.MustLoad()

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
	router.Use(middleware.Recoverer)
	router.Use(middleware.RequestID)
	router.Use(midlLog.New(loger))

	// ВАЖНО: хендлерам нужен userId в контексте — его должен класть
	// middleware авторизации (пока его в проекте нет).
	router.Get("/metrics", metrics.Metrics(loger, storage))
	router.Post("/invoice", invoice.UploadInvoice(loger, storage))

	srv := &http.Server{
		Addr:         cfg.Address,
		Handler:      router,
		ReadTimeout:  cfg.Timeout,
		WriteTimeout: cfg.Timeout,
		IdleTimeout:  cfg.IdleTimeout,
	}

	loger.Info("starting server", slog.String("address", cfg.Address))
	if err := srv.ListenAndServe(); err != nil {
		loger.Error("server stopped", sl.Err(err))
	}
}

func setupLoger(env string) *slog.Logger {
	switch env {
	case envprod:
		return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	case envdev:
		return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	default: // local
		return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	}
}
