package deleteItem

import (
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/go-chi/chi/v5"
	"log/slog"
	"net/http"
	"salesTracker/internal/lib/api/response"
	"salesTracker/internal/lib/logger/sl"
	"strconv"
)

type DeleteResponse struct {
	response.Response
}

//go:generate go run github.com/vektra/mockery/v2@v2.51.1 --name=ItemDeleter
type ItemDeleter interface {
	Delete(id int64) error
}

func New(log *slog.Logger, itemDeleter ItemDeleter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.items.deleteItem.New"

		log = log.With(
			slog.String("op", op),
		)

		idStr := chi.URLParam(r, "id")
		if idStr == "" {
			log.Error("item id is required")

			w.WriteHeader(http.StatusBadRequest)
			renderJSON(w, r, response.Error("item id is required"))

			return
		}

		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			log.Error("invalid item id format", sl.Err(err))

			w.WriteHeader(http.StatusBadRequest)
			renderJSON(w, r, response.Error("invalid item id format"))

			return
		}

		err = itemDeleter.Delete(id)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				log.Info("item not found", slog.Int64("id", id))

				w.WriteHeader(http.StatusNotFound)
				renderJSON(w, r, response.Error("item not found"))

				return
			}

			log.Error("failed to delete item", sl.Err(err))

			w.WriteHeader(http.StatusInternalServerError)
			renderJSON(w, r, response.Error("failed to delete item"))

			return
		}

		log.Info("item deleted", slog.Int64("id", id))

		renderJSON(w, r, DeleteResponse{
			Response: response.OK(),
		})
	}
}

func renderJSON(w http.ResponseWriter, r *http.Request, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}
