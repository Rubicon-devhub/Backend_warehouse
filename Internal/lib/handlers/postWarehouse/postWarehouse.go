package postwarehouse

import (
	"context"
	"log/slog"
	"net/http"
	resp "server/Internal/lib/api/response"
	"server/Internal/lib/sl"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
	"github.com/go-playground/validator/v10"
)

type CreaterWarehouse interface {
	CreateWarehouse(ownerId string, ctx context.Context, WarehouseName string) (string, error)
}

type Request struct {
	Id   string `json:"ownerid" validate:"required,uuid"`
	Name string `json:"warehousename" validate:"required,alphanium,len=30"`
}

type Respone struct {
	resp        resp.Response
	IdWarehouse string `json:"id,omitempty"`
}

func Createwarehouse(log *slog.Logger, creater CreaterWarehouse) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "Internal/lib/handlers/postWarehouse.go"

		loger := log.With(
			slog.String("op", op),
			slog.Any("reqId", middleware.GetReqID(r.Context())),
		)
		loger.Info("Loger init")
		var Req Request

		err := render.DecodeJSON(r.Body, &Req)
		if err != nil {
			loger.Error("Error decoding json in structure :", sl.Err(err))
			render.JSON(w, r, resp.Error("Invalid request payload "))
			return
		}

		loger.Info("Data decoded")
		userId, ok := r.Context().Value("userId").(string)
		if !ok {
			loger.Error("Error received owner id from request")
			render.JSON(w, r, resp.Error("Error user id"))
		}
		Req.Id = userId

		if err := validator.New().Struct(Req); err != nil {
			log.Error("Invalid request:", sl.Err(err))
			validatorErr := err.(validator.ValidationErrors)

			render.JSON(w, r, resp.ValidationErrors(validatorErr))

			return

		}

		loger.Info("data is valid")

		id, err := creater.CreateWarehouse(Req.Id, r.Context(), Req.Name)
		if err != nil {
			loger.Error("Error Create Warehouse in database", sl.Err(err))
			render.JSON(w, r, resp.Error("Error server"))
		}

		render.JSON(w, r, Respone{
			resp:        resp.OK(),
			IdWarehouse: id,
		})
	}
}
