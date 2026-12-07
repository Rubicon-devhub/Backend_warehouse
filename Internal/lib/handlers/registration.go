package handlers

import (
	"context"
	"log/slog"
	"net/http"
)

type Registr interface {
	Registration(email string, passwd_hash string, ctx context.Context) error
}

func Registration(loger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

	}
}
