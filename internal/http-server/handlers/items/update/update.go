package update

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"salesTracker/internal/lib/api/response"
	"salesTracker/internal/lib/logger/sl"
	"salesTracker/internal/models"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
)

type UpdateRequest struct {
	Amount      *float64 `json:"amount,omitempty" validate:"omitempty,min=0"`
	Date        *string  `json:"date,omitempty" validate:"omitempty"`
	Category    *string  `json:"category,omitempty" validate:"omitempty,max=100"`
	Description *string  `json:"description,omitempty"`
}

type UpdateResponse struct {
	response.Response
}

//go:generate go run github.com/vektra/mockery/v2@v2.51.1 --name=ItemUpdater
type ItemUpdater interface {
	Update(id int64, input models.ItemUpdateInput) error
}

func New(log *slog.Logger, itemUpdater ItemUpdater) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.items.update.New"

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

		var req UpdateRequest

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			log.Error("failed to decode request body", sl.Err(err))

			w.WriteHeader(http.StatusBadRequest)
			renderJSON(w, r, response.Error("invalid request body"))

			return
		}

		log.Info("request body decoded", slog.Any("request", req))

		if req.Date != nil {
			if _, err := time.Parse("2006-01-02", *req.Date); err != nil {
				log.Error("invalid date format", sl.Err(err))

				w.WriteHeader(http.StatusBadRequest)
				renderJSON(w, r, response.Error("invalid date format, expected YYYY-MM-DD"))

				return
			}
		}

		if err = validator.New().Struct(req); err != nil {
			validateErr := err.(validator.ValidationErrors)

			log.Error("invalid request", sl.Err(err))

			w.WriteHeader(http.StatusBadRequest)
			renderJSON(w, r, response.ValidationError(validateErr))

			return
		}

		err = itemUpdater.Update(id, models.ItemUpdateInput{
			Amount:      req.Amount,
			Date:        req.Date,
			Category:    req.Category,
			Description: req.Description,
		})
		if err != nil {
			log.Error("failed to update item", sl.Err(err))

			w.WriteHeader(http.StatusInternalServerError)
			renderJSON(w, r, response.Error("failed to update item"))

			return
		}

		log.Info("item updated", slog.Int64("id", id))

		renderJSON(w, r, UpdateResponse{
			Response: response.OK(),
		})
	}
}

func renderJSON(w http.ResponseWriter, r *http.Request, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}
