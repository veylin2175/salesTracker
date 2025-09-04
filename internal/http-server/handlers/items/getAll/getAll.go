package getAll

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"salesTracker/internal/lib/api/response"
	"salesTracker/internal/lib/logger/sl"
	"salesTracker/internal/models"
	"time"
)

type GetAllResponse struct {
	response.Response
	Items []models.Item `json:"items"`
}

//go:generate go run github.com/vektra/mockery/v2@v2.51.1 --name=AllItemsGetter
type AllItemsGetter interface {
	GetAll(category *string, fromDate, toDate *time.Time) ([]models.Item, error)
}

func New(log *slog.Logger, allItems AllItemsGetter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.items.get_all.New"

		log = log.With(
			slog.String("op", op),
		)

		category := r.URL.Query().Get("category")
		fromDateStr := r.URL.Query().Get("from_date")
		toDateStr := r.URL.Query().Get("to_date")

		var categoryPtr *string
		if category != "" {
			categoryPtr = &category
		}

		var fromDate, toDate *time.Time

		if fromDateStr != "" {
			parsedDate, err := time.Parse("2006-01-02", fromDateStr)
			if err != nil {
				log.Error("invalid from_date format", sl.Err(err))
				w.WriteHeader(http.StatusBadRequest)
				renderJSON(w, r, response.Error("invalid from_date format, expected YYYY-MM-DD"))
				return
			}
			fromDate = &parsedDate
		}

		if toDateStr != "" {
			parsedDate, err := time.Parse("2006-01-02", toDateStr)
			if err != nil {
				log.Error("invalid to_date format", sl.Err(err))
				w.WriteHeader(http.StatusBadRequest)
				renderJSON(w, r, response.Error("invalid to_date format, expected YYYY-MM-DD"))
				return
			}
			toDate = &parsedDate
		}

		items, err := allItems.GetAll(categoryPtr, fromDate, toDate)
		if err != nil {
			log.Error("failed to get items", sl.Err(err))
			w.WriteHeader(http.StatusInternalServerError)
			renderJSON(w, r, response.Error("failed to get items"))
			return
		}

		log.Info("items received", slog.Int("count", len(items)))

		renderJSON(w, r, GetAllResponse{
			Response: response.OK(),
			Items:    items,
		})
	}
}

func renderJSON(w http.ResponseWriter, r *http.Request, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}
