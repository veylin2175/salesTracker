package deleteItem

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	mock_delete "salesTracker/internal/http-server/handlers/items/deleteItem/mocks"
	"salesTracker/internal/lib/api/response"
	"salesTracker/internal/lib/logger/handlers/slogdiscard"
)

func TestNew_Success(t *testing.T) {
	log := slogdiscard.NewDiscardLogger()

	mockItemDeleter := mock_delete.NewItemDeleter(t)
	mockItemDeleter.On("Delete", int64(1)).Return(nil)

	handler := New(log, mockItemDeleter)

	r := chi.NewRouter()
	r.Delete("/items/{id}", handler)

	req := httptest.NewRequest(http.MethodDelete, "/items/1", nil)

	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var resp DeleteResponse
	err := json.Unmarshal(rr.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, response.StatusOK, resp.Response.Status)
}

func TestNew_InvalidIDFormat(t *testing.T) {
	log := slogdiscard.NewDiscardLogger()

	mockItemDeleter := mock_delete.NewItemDeleter(t)

	handler := New(log, mockItemDeleter)

	r := chi.NewRouter()
	r.Delete("/items/{id}", handler)

	req := httptest.NewRequest(http.MethodDelete, "/items/abc", nil)

	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)

	var resp response.Response
	err := json.Unmarshal(rr.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, response.StatusError, resp.Status)
	assert.Contains(t, resp.Error, "invalid item id format")
}

func TestNew_ItemNotFound(t *testing.T) {
	log := slogdiscard.NewDiscardLogger()

	mockItemDeleter := mock_delete.NewItemDeleter(t)
	mockItemDeleter.On("Delete", int64(999)).Return(sql.ErrNoRows)

	handler := New(log, mockItemDeleter)

	r := chi.NewRouter()
	r.Delete("/items/{id}", handler)

	req := httptest.NewRequest(http.MethodDelete, "/items/999", nil)

	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusNotFound, rr.Code)

	var resp response.Response
	err := json.Unmarshal(rr.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, response.StatusError, resp.Status)
	assert.Contains(t, resp.Error, "item not found")
}

func TestNew_ServiceError(t *testing.T) {
	log := slogdiscard.NewDiscardLogger()

	mockItemDeleter := mock_delete.NewItemDeleter(t)
	mockItemDeleter.On("Delete", int64(1)).Return(errors.New("service error"))

	handler := New(log, mockItemDeleter)

	r := chi.NewRouter()
	r.Delete("/items/{id}", handler)

	req := httptest.NewRequest(http.MethodDelete, "/items/1", nil)

	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusInternalServerError, rr.Code)

	var resp response.Response
	err := json.Unmarshal(rr.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, response.StatusError, resp.Status)
	assert.Contains(t, resp.Error, "failed to delete item")
}
