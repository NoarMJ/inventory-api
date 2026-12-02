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
) http.Handler {
	router := chi.NewRouter()

	productHandler := handler.NewProductHandler(productService)
	categoryHandler := handler.NewCategoryHandler(categoryService)

	router.Get("/api/health", handler.Health)

	// Product routes
	router.Post("/api/products", productHandler.CreateProduct)
	router.Get("/api/products", productHandler.GetProducts)
	router.Get("/api/products/{id}", productHandler.GetProductByID)
	router.Put("/api/products/{id}", productHandler.UpdateProduct)
	router.Delete("/api/products/{id}", productHandler.DeleteProduct)

	// Category routes
	router.Post("/api/categories", categoryHandler.CreateCategory)
	router.Get("/api/categories", categoryHandler.GetCategories)
	router.Get("/api/categories/{id}", categoryHandler.GetCategoryByID)
	router.Put("/api/categories/{id}", categoryHandler.UpdateCategory)
	router.Delete("/api/categories/{id}", categoryHandler.DeleteCategory)

	return router
}
