package product

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"go-pet-shop/internal/models"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	productmocks "go-pet-shop/internal/handlers/product/mocks"

	"github.com/go-chi/chi"
	"github.com/stretchr/testify/mock"
)

// Get Product - Ready
func TestGetAllProducts_Success(t *testing.T) {
	// Создаём автоматически сгенерированный мок
	storageMock := &productmocks.Products{}

	// Настраиваем ожидаемый вызов GetAllProducts
	storageMock.On("GetAllProducts", mock.Anything).
		Return([]models.Product{
			{ID: 1, Name: "Dog Food"},
		}, nil)

	// Создаем HTTP-запрос
	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	w := httptest.NewRecorder()

	// Создаем хендлер
	handler := New(slog.Default(), storageMock)

	// Вызываем обработчик
	handler.GetAllProducts(w, req)

	// Проверяем HTTP-код
	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	// Проверяем, что мок действительно вызван
	storageMock.AssertExpectations(t)

	var products []models.Product

	if err := json.Unmarshal(w.Body.Bytes(), &products); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(products) != 1 {
		t.Fatalf("expected 1 product, got %d", len(products))
	}

	if products[0].ID != 1 {
		t.Errorf("expected product ID 1, got %d", products[0].ID)
	}

	if products[0].Name != "Dog Food" {
		t.Errorf("expected product name Dog Food, got %s", products[0].Name)
	}
}
func TestGetAllProducts_Error(t *testing.T) {

	storageMock := &productmocks.Products{}

	storageMock.On("GetAllProducts", mock.Anything).
		Return([]models.Product(nil), errors.New("DB error"))

	// Создаем запрос
	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	w := httptest.NewRecorder()

	handler := New(slog.Default(), storageMock)
	handler.GetAllProducts(w, req)

	// Ожидаем HTTP 500
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}

	if !strings.Contains(w.Body.String(), "Failed to retrieve products") {
		t.Errorf("expected retrieval error message, got %s", w.Body.String())
	}

	storageMock.AssertExpectations(t)
}

// =======================
// Create Product
// =======================

func TestCreateProduct_Success(t *testing.T) {

	storageMock := &productmocks.Products{}

	storageMock.On("CreateProduct", mock.Anything, mock.Anything).
		Return(42, nil)
	// Создаём JSON с данными товара
	body := bytes.NewBufferString(
		`{"name":"Dog Food","price":100,"stock":10}`,
	)

	// Создаём HTTP-запрос
	req := httptest.NewRequest(
		http.MethodPost,
		"/products",
		body,
	)

	// Создаём место для записи ответа
	w := httptest.NewRecorder()

	// Создаём хендлер с нашим мок-сервисом
	handler := New(slog.Default(), storageMock)

	// Вызываем обработчик создания товара
	handler.CreateProduct(w, req)

	// Проверяем HTTP-статус
	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	// Структура для проверки ответа
	var response struct {
		ID      int            `json:"id"`
		Product models.Product `json:"product"`
	}

	// Декодируем JSON-ответ
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	// Проверяем ID
	if response.ID != 42 {
		t.Errorf("expected ID 42, got %d", response.ID)
	}

	// Проверяем название товара
	if response.Product.Name != "Dog Food" {
		t.Errorf("expected name Dog Food, got %s", response.Product.Name)
	}

	storageMock.AssertExpectations(t)

}

func TestCreateProduct_BadRequest(t *testing.T) {
	storageMock := &productmocks.Products{}

	// Создаём некорректный JSON
	body := bytes.NewBufferString(`{"name":`)

	// Создаём HTTP-запрос
	req := httptest.NewRequest(
		http.MethodPost,
		"/products",
		body,
	)

	// Создаём записывающее устройство
	w := httptest.NewRecorder()

	// Создаём хендлер
	handler := New(slog.Default(), storageMock)

	// Вызываем обработчик
	handler.CreateProduct(w, req)

	// Проверяем HTTP 400
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}

	if !strings.Contains(w.Body.String(), "Invalid JSON payload") {
		t.Errorf("expected error message about invalid JSON, got %s", w.Body.String())
	}

	storageMock.AssertNotCalled(t, "CreateProduct", mock.Anything, mock.Anything)

}

func TestCreateProduct_Fail(t *testing.T) {

	storageMock := &productmocks.Products{}

	storageMock.On("CreateProduct", mock.Anything, mock.Anything).
		Return(0, errors.New("DB error"))

	// Создаём корректный JSON
	body := bytes.NewBufferString(
		`{"name":"Dog Food","price":100,"stock":10}`,
	)

	// Создаём HTTP-запрос
	req := httptest.NewRequest(
		http.MethodPost,
		"/products",
		body,
	)

	// Создаём записывающее устройство
	w := httptest.NewRecorder()

	// Создаём хендлер
	handler := New(slog.Default(), storageMock)

	// Вызываем обработчик
	handler.CreateProduct(w, req)

	// Проверяем HTTP 500
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", w.Code)
	}

	// Проверяем сообщение об ошибке
	if !strings.Contains(w.Body.String(), "Failed to create product") {
		t.Errorf("expected error message about failed creation, got %s", w.Body.String())
	}

	storageMock.AssertExpectations(t)
}

// =======================
// Update Product
// =======================

func TestUpdateProduct_Success(t *testing.T) {
	storageMock := &productmocks.Products{}

	storageMock.On(
		"UpdateProduct",
		mock.Anything,
		mock.Anything,
	).Return(nil).Once()

	body := bytes.NewBufferString(
		`{"name":"Updated Food","price":150,"stock":20}`,
	)

	req := httptest.NewRequest(
		http.MethodPut,
		"/products/42",
		body,
	)

	// Добавляем ID в контекст маршрута Chi
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "42")
	req = req.WithContext(
		context.WithValue(req.Context(), chi.RouteCtxKey, rctx),
	)

	w := httptest.NewRecorder()
	handler := New(slog.Default(), storageMock)

	handler.UpdateProduct(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var response struct {
		ID      int            `json:"id"`
		Product models.Product `json:"product"`
	}

	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response.ID != 42 {
		t.Errorf("expected ID 42, got %d", response.ID)
	}

	if response.Product.Name != "Updated Food" {
		t.Errorf("expected name Updated Food, got %s", response.Product.Name)
	}

	storageMock.AssertExpectations(t)
}

func TestUpdateProduct_BadRequest(t *testing.T) {
	storageMock := &productmocks.Products{}

	body := bytes.NewBufferString(`{"name":`)

	req := httptest.NewRequest(
		http.MethodPut,
		"/products/42",
		body,
	)

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "42")
	req = req.WithContext(
		context.WithValue(req.Context(), chi.RouteCtxKey, rctx),
	)

	w := httptest.NewRecorder()
	handler := New(slog.Default(), storageMock)

	handler.UpdateProduct(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}

	if !strings.Contains(w.Body.String(), "Invalid JSON payload") {
		t.Errorf("expected invalid JSON message, got %s", w.Body.String())
	}
}

func TestUpdateProduct_Fail(t *testing.T) {
	storageMock := &productmocks.Products{}

	storageMock.On(
		"UpdateProduct",
		mock.Anything,
		mock.Anything,
	).Return(errors.New("DB error")).Once()

	body := bytes.NewBufferString(
		`{"name":"Updated Food","price":150,"stock":20}`,
	)

	req := httptest.NewRequest(
		http.MethodPut,
		"/products/42",
		body,
	)

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "42")
	req = req.WithContext(
		context.WithValue(req.Context(), chi.RouteCtxKey, rctx),
	)

	w := httptest.NewRecorder()
	handler := New(slog.Default(), storageMock)

	handler.UpdateProduct(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", w.Code)
	}

	if !strings.Contains(w.Body.String(), "Failed to update product") {
		t.Errorf("expected update error message, got %s", w.Body.String())
	}

	storageMock.AssertExpectations(t)

}

// =======================
// Delete Product
// =======================

func TestDeleteProduct_Success(t *testing.T) {
	storageMock := &productmocks.Products{}

	storageMock.On("DeleteProduct", mock.Anything, 42).
		Return(nil)

	req := httptest.NewRequest(
		http.MethodDelete,
		"/products/42",
		nil,
	)

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "42")
	req = req.WithContext(
		context.WithValue(req.Context(), chi.RouteCtxKey, rctx),
	)

	w := httptest.NewRecorder()
	handler := New(slog.Default(), storageMock)

	handler.DeleteProduct(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var response struct {
		ID      int    `json:"id"`
		Status  string `json:"status"`
		Message string `json:"message"`
	}

	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response.ID != 42 {
		t.Errorf("expected deleted product ID 42, got %d", response.ID)
	}

	if response.Status != "Product deleted successfully" {
		t.Errorf("expected success status message, got %q", response.Status)
	}

	if response.Message != "Product with ID 42 has been deleted" {
		t.Errorf("expected deletion message, got %q", response.Message)
	}

	storageMock.AssertExpectations(t)
}

func TestDeleteProduct_BadRequest(t *testing.T) {
	storageMock := &productmocks.Products{}

	req := httptest.NewRequest(
		http.MethodDelete,
		"/products/",
		nil,
	)

	rctx := chi.NewRouteContext()
	req = req.WithContext(
		context.WithValue(req.Context(), chi.RouteCtxKey, rctx),
	)

	w := httptest.NewRecorder()
	handler := New(slog.Default(), storageMock)

	handler.DeleteProduct(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}

	if !strings.Contains(w.Body.String(), "Product ID is required") {
		t.Errorf("expected missing ID message, got %s", w.Body.String())
	}

	storageMock.AssertExpectations(t)
}

func TestDeleteProduct_Fail(t *testing.T) {
	storageMock := &productmocks.Products{}

	storageMock.On("DeleteProduct", mock.Anything, 42).
		Return(errors.New("DB error"))

	req := httptest.NewRequest(
		http.MethodDelete,
		"/products/42",
		nil,
	)

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "42")
	req = req.WithContext(
		context.WithValue(req.Context(), chi.RouteCtxKey, rctx),
	)

	w := httptest.NewRecorder()
	handler := New(slog.Default(), storageMock)

	handler.DeleteProduct(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", w.Code)
	}

	if !strings.Contains(w.Body.String(), "Failed to delete product") {
		t.Errorf("expected deletion error message, got %s", w.Body.String())
	}

	storageMock.AssertExpectations(t)
}
