// Путь: server/Internal/lib/handlers/invoice/invoice.go
package invoice

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"server/Internal/lib/invoice"
	resp "server/Internal/lib/api/response"
	"server/Internal/lib/sl"
	"server/Internal/models"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
	"github.com/google/uuid"
)

const maxFileSize = 10 << 20 // 10 МБ

type Response struct {
	Response resp.Response `json:"response"`
	Added    int           `json:"added"`
	Problems []string      `json:"problems,omitempty"`
}

type InvoiceSaver interface {
	// CreateProducts должен проверить, что склад принадлежит ownerId,
	// и вставить все позиции в одной транзакции.
	CreateProducts(ctx context.Context, ownerId, warehouseId string, items []models.InvoiceItem) (int, error)
}

// UploadInvoice: POST /invoice?warehouse_id=<uuid>, multipart/form-data, поле "file" (PDF).
func UploadInvoice(loger *slog.Logger, saver InvoiceSaver) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "Internal/lib/handlers/invoice/invoice.go"
		log := loger.With(
			slog.String("op", op),
			slog.String("RequestId", middleware.GetReqID(r.Context())),
		)

		fail := func(status int, msg string, problems ...string) {
			render.Status(r, status)
			render.JSON(w, r, Response{Response: resp.Error(msg), Problems: problems})
		}

		userId, ok := r.Context().Value("userId").(string)
		if !ok || userId == "" {
			log.Error("received empty userId from request")
			fail(http.StatusUnauthorized, "failed obtaining user id")
			return
		}
		if _, err := uuid.Parse(userId); err != nil {
			log.Error("no valid userId", sl.Err(err))
			fail(http.StatusBadRequest, "no valid data")
			return
		}

		warehouseId := r.URL.Query().Get("warehouse_id")
		if warehouseId == "" {
			fail(http.StatusBadRequest, "warehouse_id is required")
			return
		}
		if _, err := uuid.Parse(warehouseId); err != nil {
			log.Error("no valid warehouse_id", sl.Err(err))
			fail(http.StatusBadRequest, "warehouse_id is not valid uuid")
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, maxFileSize)
		file, _, err := r.FormFile("file")
		if err != nil {
			log.Error("cannot get file from form", sl.Err(err))
			fail(http.StatusBadRequest, "file is required (multipart field \"file\", max 10MB)")
			return
		}
		defer file.Close()

		data, err := io.ReadAll(file)
		if err != nil {
			log.Error("cannot read file", sl.Err(err))
			fail(http.StatusBadRequest, "cannot read file")
			return
		}
		if !bytes.HasPrefix(data, []byte("%PDF-")) {
			fail(http.StatusBadRequest, "file is not a PDF")
			return
		}

		items, err := invoice.Parse(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			var vErr *invoice.ValidationError
			switch {
			case errors.As(err, &vErr):
				log.Warn("invoice validation failed", sl.Err(err))
				fail(http.StatusUnprocessableEntity, "required data is missing in invoice", vErr.Problems...)
			case errors.Is(err, invoice.ErrNoItems):
				fail(http.StatusUnprocessableEntity, "no products found in invoice")
			default:
				log.Error("cannot parse invoice", sl.Err(err))
				fail(http.StatusBadRequest, "cannot parse pdf")
			}
			return
		}

		added, err := saver.CreateProducts(r.Context(), userId, warehouseId, items)
		if err != nil {
			if errors.Is(err, models.ErrWarehouseNotFound) {
				fail(http.StatusNotFound, "warehouse not found")
				return
			}
			log.Error("cannot save products", sl.Err(err))
			fail(http.StatusInternalServerError, "Error database")
			return
		}

		log.Info("invoice imported", slog.Int("added", added))
		render.Status(r, http.StatusCreated)
		render.JSON(w, r, Response{Response: resp.OK(), Added: added})
	}
}
