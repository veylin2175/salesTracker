package create

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"salesTracker/internal/lib/api/response"
	"salesTracker/internal/lib/logger/sl"
	"salesTracker/internal/models"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
)

type Request struct {
	Amount      float64 `json:"amount" validate:"required,min=0"`
	Date        string  `json:"date" validate:"required"`
	Category    string  `json:"category" validate:"required,max=100"`
	Description string  `json:"description,omitempty"`
}

type Response struct {
	response.Response
	ID int64 `json:"id,omitempty"`
}

//go:generate go run github.com/vektra/mockery/v2@v2.51.1 --name=ItemsCreator
type ItemsCreator interface {
	Create(input models.ItemCreateInput) (int64, error)
}

func New(log *slog.Logger, itemsCreator ItemsCreator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.items.create.New"

		log = log.With(
			slog.String("op", op),
			slog.String("request_id", chi.RouteContext(r.Context()).RoutePattern()),
		)

		var req Request

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			log.Error("failed to decode request body", sl.Err(err))

			w.WriteHeader(http.StatusBadRequest)
			renderJSON(w, r, response.Error("invalid request body"))

			return
		}

		log.Info("request body decoded", slog.Any("request", req))

		if _, err := time.Parse("2006-01-02", req.Date); err != nil {
			log.Error("invalid date format", sl.Err(err))

			w.WriteHeader(http.StatusBadRequest)
			renderJSON(w, r, response.Error("invalid date format, expected YYYY-MM-DD"))

			return
		}

		if err := validator.New().Struct(req); err != nil {
			validateErr := err.(validator.ValidationErrors)

			log.Error("invalid request", sl.Err(err))

			w.WriteHeader(http.StatusBadRequest)
			renderJSON(w, r, response.ValidationError(validateErr))

			return
		}

		id, err := itemsCreator.Create(models.ItemCreateInput{
			Amount:      req.Amount,
			Date:        req.Date,
			Category:    req.Category,
			Description: req.Description,
		})
		if err != nil {
			log.Error("failed to create item", sl.Err(err))

			w.WriteHeader(http.StatusInternalServerError)
			renderJSON(w, r, response.Error("failed to create item"))

			return
		}

		log.Info("item created", slog.Int64("id", id))

		renderJSON(w, r, Response{
			Response: response.OK(),
			ID:       id,
		})
	}
}

func renderJSON(w http.ResponseWriter, r *http.Request, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}
