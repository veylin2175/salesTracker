package getAnalytics

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	mock_analytics "salesTracker/internal/http-server/handlers/analytics/getAnalytics/mocks"
	"salesTracker/internal/lib/api/response"
	"salesTracker/internal/lib/logger/handlers/slogdiscard"
	"salesTracker/internal/models"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name               string
		fromDate           string
		toDate             string
		analyticsData      *models.AnalyticsResponse
		analyticsError     error
		expectedStatusCode int
		expectedResponse   interface{}
	}{
		{
			name:     "success",
			fromDate: "2024-01-01",
			toDate:   "2024-12-31",
			analyticsData: &models.AnalyticsResponse{
				Sum:          1000.0,
				Avg:          500.0,
				Count:        2,
				Median:       500.0,
				Percentile90: 900.0,
			},
			expectedStatusCode: http.StatusOK,
			expectedResponse: GetResponse{
				Response: response.Response{Status: response.StatusOK},
				Data: &models.AnalyticsResponse{
					Sum:          1000.0,
					Avg:          500.0,
					Count:        2,
					Median:       500.0,
					Percentile90: 900.0,
				},
			},
		},
		{
			name:               "missing from date",
			fromDate:           "",
			toDate:             "2024-12-31",
			expectedStatusCode: http.StatusBadRequest,
			expectedResponse:   response.Response{Status: response.StatusError, Error: "from and to dates are required"},
		},
		{
			name:               "missing to date",
			fromDate:           "2024-01-01",
			toDate:             "",
			expectedStatusCode: http.StatusBadRequest,
			expectedResponse:   response.Response{Status: response.StatusError, Error: "from and to dates are required"},
		},
		{
			name:               "invalid from date format",
			fromDate:           "invalid-date",
			toDate:             "2024-12-31",
			expectedStatusCode: http.StatusBadRequest,
			expectedResponse:   response.Response{Status: response.StatusError, Error: "invalid from date format, expected YYYY-MM-DD"},
		},
		{
			name:               "invalid to date format",
			fromDate:           "2024-01-01",
			toDate:             "invalid-date",
			expectedStatusCode: http.StatusBadRequest,
			expectedResponse:   response.Response{Status: response.StatusError, Error: "invalid to date format, expected YYYY-MM-DD"},
		},
		{
			name:               "from date after to date",
			fromDate:           "2024-12-31",
			toDate:             "2024-01-01",
			expectedStatusCode: http.StatusBadRequest,
			expectedResponse:   response.Response{Status: response.StatusError, Error: "from date must be before or equal to to date"},
		},
		{
			name:               "analytics service error",
			fromDate:           "2024-01-01",
			toDate:             "2024-12-31",
			analyticsError:     errors.New("service error"),
			expectedStatusCode: http.StatusInternalServerError,
			expectedResponse:   response.Response{Status: response.StatusError, Error: "failed to get analytics"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log := slogdiscard.NewDiscardLogger()

			mockAnalyticsGetter := mock_analytics.NewAnalyticsGetter(t)

			if tt.analyticsData != nil || tt.analyticsError != nil {
				fromDate, _ := time.Parse("2006-01-02", tt.fromDate)
				toDate, _ := time.Parse("2006-01-02", tt.toDate)
				mockAnalyticsGetter.On("GetAnalytics", fromDate, toDate).
					Return(tt.analyticsData, tt.analyticsError).Maybe()
			}

			handler := New(log, mockAnalyticsGetter)

			req := httptest.NewRequest(http.MethodGet, "/analytics", nil)
			q := req.URL.Query()
			if tt.fromDate != "" {
				q.Add("from", tt.fromDate)
			}
			if tt.toDate != "" {
				q.Add("to", tt.toDate)
			}
			req.URL.RawQuery = q.Encode()

			rr := httptest.NewRecorder()

			handler.ServeHTTP(rr, req)

			assert.Equal(t, tt.expectedStatusCode, rr.Code)

			if tt.expectedStatusCode == http.StatusOK {
				var resp GetResponse
				err := json.Unmarshal(rr.Body.Bytes(), &resp)
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedResponse.(GetResponse).Response.Status, resp.Response.Status)
				if tt.expectedResponse.(GetResponse).Data != nil && resp.Data != nil {
					assert.Equal(t, tt.expectedResponse.(GetResponse).Data.Sum, resp.Data.Sum)
					assert.Equal(t, tt.expectedResponse.(GetResponse).Data.Avg, resp.Data.Avg)
					assert.Equal(t, tt.expectedResponse.(GetResponse).Data.Count, resp.Data.Count)
					assert.Equal(t, tt.expectedResponse.(GetResponse).Data.Median, resp.Data.Median)
					assert.Equal(t, tt.expectedResponse.(GetResponse).Data.Percentile90, resp.Data.Percentile90)
				}
			} else {
				var resp response.Response
				err := json.Unmarshal(rr.Body.Bytes(), &resp)
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedResponse.(response.Response).Status, resp.Status)
				if tt.expectedResponse.(response.Response).Error != "" {
					assert.Contains(t, resp.Error, strings.Split(tt.expectedResponse.(response.Response).Error, ",")[0])
				}
			}
		})
	}
}
