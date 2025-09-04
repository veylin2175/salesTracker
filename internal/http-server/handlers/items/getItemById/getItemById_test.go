package getItemById

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	mock_getbyid "salesTracker/internal/http-server/handlers/items/getItemById/mocks"
	"salesTracker/internal/lib/api/response"
	"salesTracker/internal/lib/logger/handlers/slogdiscard"
	"salesTracker/internal/models"
)

func TestNew_Success(t *testing.T) {
	log := slogdiscard.NewDiscardLogger()

	testDate, _ := time.Parse("2006-01-02", "2024-03-15")
	testItem := &models.Item{
		ID:          1,
		Amount:      1500.50,
		Date:        testDate,
		Category:    "доход",
		Description: "Зарплата",
	}

	mockItemByIdGetter := mock_getbyid.NewItemByIdGetter(t)
	mockItemByIdGetter.On("GetByID", int64(1)).Return(testItem, nil)

	handler := New(log, mockItemByIdGetter)

	r := chi.NewRouter()
	r.Get("/items/{id}", handler)

	req := httptest.NewRequest(http.MethodGet, "/items/1", nil)

	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var resp GetResponse
	err := json.Unmarshal(rr.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, response.StatusOK, resp.Response.Status)
	assert.NotNil(t, resp.Item)
	assert.Equal(t, int64(1), resp.Item.ID)
	assert.Equal(t, 1500.50, resp.Item.Amount)
	assert.Equal(t, "доход", resp.Item.Category)
	assert.Equal(t, "Зарплата", resp.Item.Description)
}

func TestNew_ItemNotFound(t *testing.T) {
	log := slogdiscard.NewDiscardLogger()

	mockItemByIdGetter := mock_getbyid.NewItemByIdGetter(t)
	mockItemByIdGetter.On("GetByID", int64(999)).Return((*models.Item)(nil), sql.ErrNoRows)

	handler := New(log, mockItemByIdGetter)

	r := chi.NewRouter()
	r.Get("/items/{id}", handler)

	req := httptest.NewRequest(http.MethodGet, "/items/999", nil)

	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusNotFound, rr.Code)

	var resp response.Response
	err := json.Unmarshal(rr.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, response.StatusError, resp.Status)
	assert.Contains(t, resp.Error, "item not found")
}

func TestNew_ItemReturnsNil(t *testing.T) {
	log := slogdiscard.NewDiscardLogger()

	mockItemByIdGetter := mock_getbyid.NewItemByIdGetter(t)
	mockItemByIdGetter.On("GetByID", int64(1)).Return((*models.Item)(nil), nil)

	handler := New(log, mockItemByIdGetter)

	r := chi.NewRouter()
	r.Get("/items/{id}", handler)

	req := httptest.NewRequest(http.MethodGet, "/items/1", nil)

	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusNotFound, rr.Code)

	var resp response.Response
	err := json.Unmarshal(rr.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, response.StatusError, resp.Status)
	assert.Contains(t, resp.Error, "item not found")
}

func TestNew_InvalidIDFormat(t *testing.T) {
	log := slogdiscard.NewDiscardLogger()

	mockItemByIdGetter := mock_getbyid.NewItemByIdGetter(t)

	handler := New(log, mockItemByIdGetter)

	r := chi.NewRouter()
	r.Get("/items/{id}", handler)

	req := httptest.NewRequest(http.MethodGet, "/items/abc", nil)

	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)

	var resp response.Response
	err := json.Unmarshal(rr.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, response.StatusError, resp.Status)
	assert.Contains(t, resp.Error, "invalid item id format")
}

func TestNew_MissingID(t *testing.T) {
	log := slogdiscard.NewDiscardLogger()

	mockItemByIdGetter := mock_getbyid.NewItemByIdGetter(t)

	handler := New(log, mockItemByIdGetter)

	r := chi.NewRouter()
	r.Get("/items/{id}", handler)

	req := httptest.NewRequest(http.MethodGet, "/items/", nil)

	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusNotFound, rr.Code)
}

func TestNew_ServiceError(t *testing.T) {
	log := slogdiscard.NewDiscardLogger()

	mockItemByIdGetter := mock_getbyid.NewItemByIdGetter(t)
	mockItemByIdGetter.On("GetByID", int64(1)).Return((*models.Item)(nil), errors.New("service error"))

	handler := New(log, mockItemByIdGetter)

	r := chi.NewRouter()
	r.Get("/items/{id}", handler)

	req := httptest.NewRequest(http.MethodGet, "/items/1", nil)

	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusInternalServerError, rr.Code)

	var resp response.Response
	err := json.Unmarshal(rr.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, response.StatusError, resp.Status)
	assert.Contains(t, resp.Error, "failed to get item")
}
