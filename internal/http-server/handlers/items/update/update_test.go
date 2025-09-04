package update

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	mock_update "salesTracker/internal/http-server/handlers/items/update/mocks"
	"salesTracker/internal/lib/api/response"
	"salesTracker/internal/lib/logger/handlers/slogdiscard"
	"salesTracker/internal/models"
)

func TestNew_Success(t *testing.T) {
	log := slogdiscard.NewDiscardLogger()

	mockItemUpdater := mock_update.NewItemUpdater(t)
	mockItemUpdater.On("Update", int64(1), mock.MatchedBy(func(input models.ItemUpdateInput) bool {
		return input.Amount != nil && *input.Amount == 1500.50 &&
			input.Category != nil && *input.Category == "доход" &&
			input.Description != nil && *input.Description == "Обновленная зарплата"
	})).Return(nil)

	handler := New(log, mockItemUpdater)

	r := chi.NewRouter()
	r.Put("/items/{id}", handler)

	requestBody := `{
		"amount": 1500.50,
		"category": "доход",
		"description": "Обновленная зарплата"
	}`

	req := httptest.NewRequest(http.MethodPut, "/items/1", bytes.NewBufferString(requestBody))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var resp UpdateResponse
	err := json.Unmarshal(rr.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, response.StatusOK, resp.Response.Status)
}

func TestNew_PartialUpdate(t *testing.T) {
	log := slogdiscard.NewDiscardLogger()

	mockItemUpdater := mock_update.NewItemUpdater(t)
	mockItemUpdater.On("Update", int64(1), mock.MatchedBy(func(input models.ItemUpdateInput) bool {
		return input.Description != nil && *input.Description == "Только описание обновлено" &&
			input.Amount == nil && input.Category == nil && input.Date == nil
	})).Return(nil)

	handler := New(log, mockItemUpdater)

	r := chi.NewRouter()
	r.Put("/items/{id}", handler)

	requestBody := `{
		"description": "Только описание обновлено"
	}`

	req := httptest.NewRequest(http.MethodPut, "/items/1", bytes.NewBufferString(requestBody))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var resp UpdateResponse
	err := json.Unmarshal(rr.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, response.StatusOK, resp.Response.Status)
}

func TestNew_InvalidJSON(t *testing.T) {
	log := slogdiscard.NewDiscardLogger()

	mockItemUpdater := mock_update.NewItemUpdater(t)

	handler := New(log, mockItemUpdater)

	r := chi.NewRouter()
	r.Put("/items/{id}", handler)

	requestBody := `{"invalid json"`

	req := httptest.NewRequest(http.MethodPut, "/items/1", bytes.NewBufferString(requestBody))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)

	var resp response.Response
	err := json.Unmarshal(rr.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, response.StatusError, resp.Status)
	assert.Contains(t, resp.Error, "invalid request body")
}

func TestNew_InvalidIDFormat(t *testing.T) {
	log := slogdiscard.NewDiscardLogger()

	mockItemUpdater := mock_update.NewItemUpdater(t)

	handler := New(log, mockItemUpdater)

	r := chi.NewRouter()
	r.Put("/items/{id}", handler)

	requestBody := `{
		"description": "Тестовое описание"
	}`

	req := httptest.NewRequest(http.MethodPut, "/items/abc", bytes.NewBufferString(requestBody))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)

	var resp response.Response
	err := json.Unmarshal(rr.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, response.StatusError, resp.Status)
	assert.Contains(t, resp.Error, "invalid item id format")
}

func TestNew_InvalidDate(t *testing.T) {
	log := slogdiscard.NewDiscardLogger()

	mockItemUpdater := mock_update.NewItemUpdater(t)

	handler := New(log, mockItemUpdater)

	r := chi.NewRouter()
	r.Put("/items/{id}", handler)

	requestBody := `{
		"date": "invalid-date"
	}`

	req := httptest.NewRequest(http.MethodPut, "/items/1", bytes.NewBufferString(requestBody))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)

	var resp response.Response
	err := json.Unmarshal(rr.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, response.StatusError, resp.Status)
	assert.Contains(t, resp.Error, "invalid date format")
}

func TestNew_ValidationError(t *testing.T) {
	log := slogdiscard.NewDiscardLogger()

	mockItemUpdater := mock_update.NewItemUpdater(t)

	handler := New(log, mockItemUpdater)

	r := chi.NewRouter()
	r.Put("/items/{id}", handler)

	requestBody := `{
		"amount": -100.0
	}`

	req := httptest.NewRequest(http.MethodPut, "/items/1", bytes.NewBufferString(requestBody))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)

	var resp response.Response
	err := json.Unmarshal(rr.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, response.StatusError, resp.Status)
	assert.Contains(t, resp.Error, "field Amount")
}

func TestNew_ServiceError(t *testing.T) {
	log := slogdiscard.NewDiscardLogger()

	mockItemUpdater := mock_update.NewItemUpdater(t)
	mockItemUpdater.On("Update", int64(1), mock.MatchedBy(func(input models.ItemUpdateInput) bool {
		return input.Description != nil && *input.Description == "Тестовое описание"
	})).Return(errors.New("service error"))

	handler := New(log, mockItemUpdater)

	r := chi.NewRouter()
	r.Put("/items/{id}", handler)

	requestBody := `{
		"description": "Тестовое описание"
	}`

	req := httptest.NewRequest(http.MethodPut, "/items/1", bytes.NewBufferString(requestBody))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusInternalServerError, rr.Code)

	var resp response.Response
	err := json.Unmarshal(rr.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, response.StatusError, resp.Status)
	assert.Contains(t, resp.Error, "failed to update item")
}
