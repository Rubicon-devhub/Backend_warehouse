package getallwarehouse

import (
	"context"
	"log/slog"
	"net/http"
	resp "server/Internal/lib/api/response"
	"server/Internal/lib/sl"
	"server/Internal/models"
	"uuid"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
)

type Response struct {
	resp         resp.Response
	AllWarehouse []models.Warehouse
}
type GeterWarehouse interface {
	GetAllWarehouseFromUserId(owner_id string, ctx context.Context) ([]models.Warehouse, error)
}

func GetWarehouse(log *slog.Logger, Geter GeterWarehouse) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "Internal/lib/handlers/getAllWarehouse.go"

		loger := log.With(
			slog.String("op", op),
			slog.Any("reqId", middleware.GetReqID(r.Context())),
		)
		loger.Info("Loger init")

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

		loger.Info("User id is valid")

		warehouses, err := Geter.GetAllWarehouseFromUserId(userId, r.Context())
		if err != nil {
			loger.Error("Error request to database", sl.Err(err))
			render.JSON(w, r, resp.Error("Error server"))
		}

		render.JSON(w, r, Response{
			resp:         resp.OK(),
			AllWarehouse: warehouses,
		})

	}
}
