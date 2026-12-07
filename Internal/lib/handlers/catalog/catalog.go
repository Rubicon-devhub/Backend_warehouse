package catalog

import (
	"context"
	"log/slog"
	"net/http"
	resp "server/Internal/lib/api/response"
	"server/Internal/lib/sl"
	"server/Internal/models"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
	"github.com/google/uuid"
)

type Response struct {
	Respons  resp.Response
	Products []models.Product
}

type Getter interface {
	GetProduct(ownerId string, warehouse_id string, ctx context.Context) ([]models.Product, error)
}

func GetCatalog(loger *slog.Logger, getter Getter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "Internal/lib/handlers/catalog.go"
		log := loger.With(
			slog.String("op", op),
			slog.String("RequestId", middleware.GetReqID(r.Context())),
		)

		log.Info("log init")

		userId, ok := r.Context().Value("userId").(string)
		if !ok || userId == "" {
			log.Error("received empty userId from request")
			render.JSON(w, r, resp.Error("failed obtaining user id"))
			return

		} else {

			if _, err := uuid.Parse(userId); err != nil {

				log.Error("no valid userId:", sl.Err(err))
				render.JSON(w, r, resp.Error("no valid data"))
				return
			}
		}
		warehouseId := r.URL.Query().Get("warehouse_id")
		if warehouseId == "" {
			log.Error("empty query parametr has been received: ")
			render.JSON(w, r, resp.Error("empty value"))
			return
		} else {
			if _, err := uuid.Parse(warehouseId); err != nil {
				log.Error("no valid query parametr has been received: ", sl.Err(err))
				render.JSON(w, r, resp.Error("no valid data"))
				return
			}

		}

		products, err := getter.GetProduct(userId, warehouseId, r.Context())
		if err != nil {
			log.Error("Error received  table product: ", sl.Err(err))
			render.JSON(w, r, resp.Error("Error database"))
			return
		}

		loger.Info("products received")
		render.JSON(w, r, Response{
			Respons:  resp.OK(),
			Products: products,
		})
	}
}
