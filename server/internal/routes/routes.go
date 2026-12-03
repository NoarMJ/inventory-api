package routes

import (
	"net/http"

	"github.com/NoarMJ/inventory-api/internal/handler"
	"github.com/NoarMJ/inventory-api/internal/service"

	"github.com/go-chi/chi/v5"
)

func Setup(
	productService *service.ProductService,
	categoryService *service.CategoryService,
	stockService *service.StockService,
) http.Handler {
	router := chi.NewRouter()

	productHandler := handler.NewProductHandler(productService)
	categoryHandler := handler.NewCategoryHandler(categoryService)
	stockHandler := handler.NewStockHandler(stockService)

	router.Get("/api/health", handler.Health)

	// Product routes
	router.Post("/api/products", productHandler.CreateProduct)
	router.Get("/api/products", productHandler.GetProducts)
	router.Get("/api/products/{id}", productHandler.GetProductByID)
	router.Put("/api/products/{id}", productHandler.UpdateProduct)
	router.Delete("/api/products/{id}", productHandler.DeleteProduct)

	// Stock routes (per product)
	router.Post("/api/products/{id}/stock/in", stockHandler.StockIn)
	router.Post("/api/products/{id}/stock/out", stockHandler.StockOut)
	router.Post("/api/products/{id}/stock/adjust", stockHandler.AdjustStock)
	router.Get("/api/products/{id}/stock/movements", stockHandler.GetMovements)

	// Category routes
	router.Post("/api/categories", categoryHandler.CreateCategory)
	router.Get("/api/categories", categoryHandler.GetCategories)
	router.Get("/api/categories/{id}", categoryHandler.GetCategoryByID)
	router.Put("/api/categories/{id}", categoryHandler.UpdateCategory)
	router.Delete("/api/categories/{id}", categoryHandler.DeleteCategory)

	return router
}
