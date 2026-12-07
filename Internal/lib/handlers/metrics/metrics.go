package metrics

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
	Response resp.Response
	Metric   models.Metrics
}

type Metricdb interface {
	GetMetrics(ctx context.Context, ownerId string, warehouseId string) (models.Metrics, error)
}

func Metrics(loger *slog.Logger, metricDb Metricdb) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "Internal/lib/handlers/metrics.go"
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
			
		}else  {
			
			if _, err := uuid.Parse(userId); err != nil{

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
		}else{
			if _, err := uuid.Parse(warehouseId); err != nil {
				log.Error("no valid query parametr has been received: ", sl.Err(err))
				render.JSON(w, r, resp.Error("no valid data"))
				return 
			}

		}
		log.Info("value received")
		
		metrics, err := metricDb.GetMetrics(r.Context(), userId, warehouseId)
		if err != nil {
			log.Error("Error obtaining the metrics", sl.Err(err))

			render.JSON(w, r, resp.Error("Error obtaining data "))
			return 
		}
		log.Info("Query successfully")

		
		render.JSON(w, r,Response{
			Response: resp.OK(),
			Metric: metrics,
		})
	}
}
