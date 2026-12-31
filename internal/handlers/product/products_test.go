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

	"github.com/go-chi/chi"
)

// Get Product - Ready
func TestGetAllProducts_Success(t *testing.T) {
	// Мокаем storage — он вернёт один продукт.
	mock := &ProductsMock{
		GetAllProductsFunc: func(ctx context.Context) ([]models.Product, error) {
			return []models.Product{
				{ID: 1, Name: "Dog Food"},
			}, nil
		},
	}

	// Создаем HTTP-запрос GET /products
	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	w := httptest.NewRecorder()

	// Создаем хендлер с мок-хранилищем
	handler := New(slog.Default(), mock)

	// Вызываем метод GetAllProducts, который является http.HandlerFunc
	handler.GetAllProducts(w, req)

	// Проверяем HTTP-код
	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
}
func TestGetAllProducts_Error(t *testing.T) {
	// Мокаем storage — он будет возвращать ошибку
	mock := &ProductsMock{
		GetAllProductsFunc: func(ctx context.Context) ([]models.Product, error) {
			return nil, errors.New("DB error")
		},
	}

	// Создаем запрос
	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	w := httptest.NewRecorder()

	handler := New(slog.Default(), mock)
	handler.GetAllProducts(w, req)

	// Ожидаем HTTP 500
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}

// =======================
// Create Product
// =======================

func TestCreateProduct_Success(t *testing.T) {
	mock := &ProductsMock{
		CreateProductFunc: func(
			ctx context.Context,
			product models.Product,
		) (int, error) {
			return 42, nil
		},
	}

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
	handler := New(slog.Default(), mock)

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

}

func TestCreateProduct_BadRequest(t *testing.T) {
	// Создаём пустой мок
	mock := &ProductsMock{}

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
	handler := New(slog.Default(), mock)

	// Вызываем обработчик
	handler.CreateProduct(w, req)

	// Проверяем HTTP 400
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}

	if !strings.Contains(w.Body.String(), "Invalid JSON payload") {
		t.Errorf("expected error message about invalid JSON, got %s", w.Body.String())
	}

}

func TestCreateProduct_Fail(t *testing.T) {
	// Создаём мок с ошибкой сервиса
	mock := &ProductsMock{
		CreateProductFunc: func(
			ctx context.Context,
			product models.Product,
		) (int, error) {
			return 0, errors.New("DB error")
		},
	}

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
	handler := New(slog.Default(), mock)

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
}

// =======================
// Update Product
// =======================

func TestUpdateProduct_Success(t *testing.T) {
	mock := &ProductsMock{
		UpdateProductFunc: func(
			ctx context.Context,
			product models.Product,
		) error {
			return nil
		},
	}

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
	handler := New(slog.Default(), mock)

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
}

func TestUpdateProduct_BadRequest(t *testing.T) {
	mock := &ProductsMock{}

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
	handler := New(slog.Default(), mock)

	handler.UpdateProduct(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}

	if !strings.Contains(w.Body.String(), "Invalid JSON payload") {
		t.Errorf("expected invalid JSON message, got %s", w.Body.String())
	}
}

func TestUpdateProduct_Fail(t *testing.T) {
	mock := &ProductsMock{
		UpdateProductFunc: func(
			ctx context.Context,
			product models.Product,
		) error {
			return errors.New("DB error")
		},
	}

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
	handler := New(slog.Default(), mock)

	handler.UpdateProduct(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", w.Code)
	}

	if !strings.Contains(w.Body.String(), "Failed to update product") {
		t.Errorf("expected update error message, got %s", w.Body.String())
	}
}

// =======================
// Delete Product
// =======================

func TestDeleteProduct_Success(t *testing.T) {
	mock := &ProductsMock{
		DeleteProductFunc: func(
			ctx context.Context,
			id int,
		) error {
			return nil
		},
	}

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
	handler := New(slog.Default(), mock)

	handler.DeleteProduct(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
}

func TestDeleteProduct_BadRequest(t *testing.T) {
	mock := &ProductsMock{}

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
	handler := New(slog.Default(), mock)

	handler.DeleteProduct(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
}

func TestDeleteProduct_Fail(t *testing.T) {
	mock := &ProductsMock{
		DeleteProductFunc: func(
			ctx context.Context,
			id int,
		) error {
			return errors.New("DB error")
		},
	}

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
	handler := New(slog.Default(), mock)

	handler.DeleteProduct(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", w.Code)
	}
}
