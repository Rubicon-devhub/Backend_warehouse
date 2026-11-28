package handlers

import (
	"context"
	"log/slog"
	"net/http"
	"server/Internal/lib/api/response"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
)

type Request struct {
	Id string `json:"id" validate:"required,uuid"`
}

type Metricdb interface {
	ProductSumPrice(warehouseId string, ctx context.Context) (int, error)
	AllproductCount(warehouseId string, ctx context.Context) (int, error)
}

func Metrics(loger *slog.Logger, metricDb Metricdb) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "Internal/lib/handlers/metrics.go"
		log := loger.With(
			slog.String("op", op),
			slog.String("RequestId", middleware.GetReqID(r.Context())),
		)

		log.Info("log init")
		var req Request

		err := render.DecodeJSON(r.Body, req)
		if err != nil {
			log.Error("%v Error decode json: %s", op, err)
			render.JSON(w, r, response.Error("failed decode request body"))
		}

	}
}
