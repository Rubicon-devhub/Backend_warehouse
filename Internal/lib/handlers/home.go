package handlers

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5/middleware"
)

type homeDb interface {
}

func Home(log *slog.Logger, homer homeDb) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "Internal/lib/handlers/home.go/home"
		loger := slog.With(
			slog.String("op", op),
			slog.String("requestId", middleware.GetReqID(r.Context())),
		)

		loger.Info("Loger init")

		
	}
}
