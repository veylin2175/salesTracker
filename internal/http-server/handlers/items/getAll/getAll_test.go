package getAll

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	mock_getall "salesTracker/internal/http-server/handlers/items/getAll/mocks"
	"salesTracker/internal/lib/api/response"
	"salesTracker/internal/lib/logger/handlers/slogdiscard"
	"salesTracker/internal/models"
)

func TestNew_Success(t *testing.T) {
	log := slogdiscard.NewDiscardLogger()

	testDate, _ := time.Parse("2006-01-02", "2024-03-15")
	testItems := []models.Item{
		{
			ID:          1,
			Amount:      1500.50,
			Date:        testDate,
			Category:    "доход",
			Description: "Зарплата",
		},
		{
			ID:          2,
			Amount:      300.00,
			Date:        testDate,
			Category:    "расход",
			Description: "Покупки",
		},
	}

	mockAllItemsGetter := mock_getall.NewAllItemsGetter(t)
	mockAllItemsGetter.On("GetAll", (*string)(nil), (*time.Time)(nil), (*time.Time)(nil)).
		Return(testItems, nil)

	handler := New(log, mockAllItemsGetter)

	req := httptest.NewRequest(http.MethodGet, "/items", nil)

	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var resp GetAllResponse
	err := json.Unmarshal(rr.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, response.StatusOK, resp.Response.Status)
	assert.Equal(t, 2, len(resp.Items))
	assert.Equal(t, int64(1), resp.Items[0].ID)
	assert.Equal(t, 1500.50, resp.Items[0].Amount)
	assert.Equal(t, "доход", resp.Items[0].Category)
}

func TestNew_SuccessWithCategoryFilter(t *testing.T) {
	log := slogdiscard.NewDiscardLogger()

	testDate, _ := time.Parse("2006-01-02", "2024-03-15")
	testItems := []models.Item{
		{
			ID:          1,
			Amount:      1500.50,
			Date:        testDate,
			Category:    "доход",
			Description: "Зарплата",
		},
	}

	category := "доход"
	mockAllItemsGetter := mock_getall.NewAllItemsGetter(t)
	mockAllItemsGetter.On("GetAll", &category, (*time.Time)(nil), (*time.Time)(nil)).
		Return(testItems, nil)

	handler := New(log, mockAllItemsGetter)

	req := httptest.NewRequest(http.MethodGet, "/items?category=доход", nil)

	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var resp GetAllResponse
	err := json.Unmarshal(rr.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, response.StatusOK, resp.Response.Status)
	assert.Equal(t, 1, len(resp.Items))
	assert.Equal(t, "доход", resp.Items[0].Category)
}

func TestNew_SuccessWithDateFilters(t *testing.T) {
	log := slogdiscard.NewDiscardLogger()

	testDate, _ := time.Parse("2006-01-02", "2024-03-15")
	testItems := []models.Item{
		{
			ID:          1,
			Amount:      1500.50,
			Date:        testDate,
			Category:    "доход",
			Description: "Зарплата",
		},
	}

	fromDate, _ := time.Parse("2006-01-02", "2024-01-01")
	toDate, _ := time.Parse("2006-01-02", "2024-12-31")
	mockAllItemsGetter := mock_getall.NewAllItemsGetter(t)
	mockAllItemsGetter.On("GetAll", (*string)(nil), &fromDate, &toDate).
		Return(testItems, nil)

	handler := New(log, mockAllItemsGetter)

	req := httptest.NewRequest(http.MethodGet, "/items?from_date=2024-01-01&to_date=2024-12-31", nil)

	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var resp GetAllResponse
	err := json.Unmarshal(rr.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, response.StatusOK, resp.Response.Status)
	assert.Equal(t, 1, len(resp.Items))
}

func TestNew_InvalidFromDate(t *testing.T) {
	log := slogdiscard.NewDiscardLogger()

	mockAllItemsGetter := mock_getall.NewAllItemsGetter(t)

	handler := New(log, mockAllItemsGetter)

	req := httptest.NewRequest(http.MethodGet, "/items?from_date=invalid-date", nil)

	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)

	var resp response.Response
	err := json.Unmarshal(rr.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, response.StatusError, resp.Status)
	assert.Contains(t, resp.Error, "invalid from_date format")
}

func TestNew_InvalidToDate(t *testing.T) {
	log := slogdiscard.NewDiscardLogger()

	mockAllItemsGetter := mock_getall.NewAllItemsGetter(t)

	handler := New(log, mockAllItemsGetter)

	req := httptest.NewRequest(http.MethodGet, "/items?to_date=invalid-date", nil)

	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)

	var resp response.Response
	err := json.Unmarshal(rr.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, response.StatusError, resp.Status)
	assert.Contains(t, resp.Error, "invalid to_date format")
}

func TestNew_ServiceError(t *testing.T) {
	log := slogdiscard.NewDiscardLogger()

	mockAllItemsGetter := mock_getall.NewAllItemsGetter(t)
	mockAllItemsGetter.On("GetAll", (*string)(nil), (*time.Time)(nil), (*time.Time)(nil)).
		Return([]models.Item{}, errors.New("service error"))

	handler := New(log, mockAllItemsGetter)

	req := httptest.NewRequest(http.MethodGet, "/items", nil)

	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusInternalServerError, rr.Code)

	var resp response.Response
	err := json.Unmarshal(rr.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, response.StatusError, resp.Status)
	assert.Contains(t, resp.Error, "failed to get items")
}

func TestNew_EmptyResult(t *testing.T) {
	log := slogdiscard.NewDiscardLogger()

	mockAllItemsGetter := mock_getall.NewAllItemsGetter(t)
	mockAllItemsGetter.On("GetAll", (*string)(nil), (*time.Time)(nil), (*time.Time)(nil)).
		Return([]models.Item{}, nil)

	handler := New(log, mockAllItemsGetter)

	req := httptest.NewRequest(http.MethodGet, "/items", nil)

	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var resp GetAllResponse
	err := json.Unmarshal(rr.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, response.StatusOK, resp.Response.Status)
	assert.Equal(t, 0, len(resp.Items))
}
