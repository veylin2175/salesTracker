package create

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	mock_create "salesTracker/internal/http-server/handlers/items/create/mocks"
	"salesTracker/internal/lib/api/response"
	"salesTracker/internal/lib/logger/handlers/slogdiscard"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name               string
		requestBody        interface{}
		serviceID          int64
		serviceError       error
		expectedStatusCode int
		expectedResponse   interface{}
	}{
		{
			name: "success",
			requestBody: Request{
				Amount:      1500.50,
				Date:        "2024-03-15",
				Category:    "доход",
				Description: "Зарплата",
			},
			serviceID:          1,
			expectedStatusCode: http.StatusOK,
			expectedResponse: Response{
				Response: response.Response{Status: response.StatusOK},
				ID:       1,
			},
		},
		{
			name:               "invalid json",
			requestBody:        "invalid json",
			expectedStatusCode: http.StatusBadRequest,
			expectedResponse:   response.Response{Status: response.StatusError, Error: "invalid request body"},
		},
		{
			name: "invalid date format",
			requestBody: Request{
				Amount:      1500.50,
				Date:        "invalid-date",
				Category:    "доход",
				Description: "Зарплата",
			},
			expectedStatusCode: http.StatusBadRequest,
			expectedResponse:   response.Response{Status: response.StatusError, Error: "invalid date format, expected YYYY-MM-DD"},
		},
		{
			name: "missing required fields",
			requestBody: Request{
				Amount: 1500.50,
				Date:   "2024-03-15",
				// Category отсутствует
			},
			expectedStatusCode: http.StatusBadRequest,
			expectedResponse: response.Response{
				Status: response.StatusError,
				Error:  "field Category is a required field",
			},
		},
		{
			name: "service error",
			requestBody: Request{
				Amount:      1500.50,
				Date:        "2024-03-15",
				Category:    "доход",
				Description: "Зарплата",
			},
			serviceError:       errors.New("service error"),
			expectedStatusCode: http.StatusInternalServerError,
			expectedResponse:   response.Response{Status: response.StatusError, Error: "failed to create item"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log := slogdiscard.NewDiscardLogger()

			mockItemsCreator := mock_create.NewItemsCreator(t)

			if req, ok := tt.requestBody.(Request); ok {
				if _, dateParseErr := json.Marshal(req); dateParseErr == nil {
					mockItemsCreator.On("Create", mock.AnythingOfType("models.ItemCreateInput")).
						Return(tt.serviceID, tt.serviceError).Maybe()
				}
			}

			handler := New(log, mockItemsCreator)

			var body []byte
			if str, ok := tt.requestBody.(string); ok {
				body = []byte(str)
			} else {
				body, _ = json.Marshal(tt.requestBody)
			}

			req := httptest.NewRequest(http.MethodPost, "/items", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			rr := httptest.NewRecorder()

			handler.ServeHTTP(rr, req)

			assert.Equal(t, tt.expectedStatusCode, rr.Code)

			if tt.expectedStatusCode == http.StatusOK {
				var resp Response
				err := json.Unmarshal(rr.Body.Bytes(), &resp)
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedResponse.(Response).Response.Status, resp.Response.Status)
				assert.Equal(t, tt.expectedResponse.(Response).ID, resp.ID)
			} else {
				var resp response.Response
				err := json.Unmarshal(rr.Body.Bytes(), &resp)
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedResponse.(response.Response).Status, resp.Status)

				if tt.expectedResponse.(response.Response).Error != "" {
					expectedError := tt.expectedResponse.(response.Response).Error
					if strings.Contains(expectedError, "field") {
						assert.Contains(t, resp.Error, "field")
					} else {
						assert.Contains(t, resp.Error, expectedError)
					}
				}
			}
		})
	}
}
