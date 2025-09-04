package getAnalytics

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"salesTracker/internal/lib/api/response"
	"salesTracker/internal/lib/logger/sl"
	"salesTracker/internal/models"
	"time"
)

type GetResponse struct {
	response.Response
	Data *models.AnalyticsResponse `json:"data"`
}

//go:generate go run github.com/vektra/mockery/v2@v2.51.1 --name=AnalyticsGetter
type AnalyticsGetter interface {
	GetAnalytics(fromDate, toDate time.Time) (*models.AnalyticsResponse, error)
}

func New(log *slog.Logger, analyticsGetter AnalyticsGetter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.analytics.get.New"

		log = log.With(
			slog.String("op", op),
		)

		fromDateStr := r.URL.Query().Get("from")
		toDateStr := r.URL.Query().Get("to")

		if fromDateStr == "" || toDateStr == "" {
			log.Error("from and to dates are required")

			w.WriteHeader(http.StatusBadRequest)
			renderJSON(w, r, response.Error("from and to dates are required"))

			return
		}

		fromDate, err := time.Parse("2006-01-02", fromDateStr)
		if err != nil {
			log.Error("invalid from date format", sl.Err(err))

			w.WriteHeader(http.StatusBadRequest)
			renderJSON(w, r, response.Error("invalid from date format, expected YYYY-MM-DD"))

			return
		}

		toDate, err := time.Parse("2006-01-02", toDateStr)
		if err != nil {
			log.Error("invalid to date format", sl.Err(err))

			w.WriteHeader(http.StatusBadRequest)
			renderJSON(w, r, response.Error("invalid to date format, expected YYYY-MM-DD"))

			return
		}

		if fromDate.After(toDate) {
			log.Error("from date must be before or equal to to date")

			w.WriteHeader(http.StatusBadRequest)
			renderJSON(w, r, response.Error("from date must be before or equal to to date"))

			return
		}

		analyticsData, err := analyticsGetter.GetAnalytics(fromDate, toDate)
		if err != nil {
			log.Error("failed to get analytics", sl.Err(err))

			w.WriteHeader(http.StatusInternalServerError)
			renderJSON(w, r, response.Error("failed to get analytics"))

			return
		}

		log.Info("analytics received",
			slog.String("from", fromDateStr),
			slog.String("to", toDateStr))

		renderJSON(w, r, GetResponse{
			Response: response.OK(),
			Data:     analyticsData,
		})
	}
}

func renderJSON(w http.ResponseWriter, r *http.Request, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}
