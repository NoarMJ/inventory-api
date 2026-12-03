package main

import (
	"log"
	"net/http"
	"time"

	"github.com/NoarMJ/inventory-api/internal/config"
	"github.com/NoarMJ/inventory-api/internal/database"
	"github.com/NoarMJ/inventory-api/internal/repository"
	"github.com/NoarMJ/inventory-api/internal/routes"
	"github.com/NoarMJ/inventory-api/internal/service"
)

func main() {
	// 1. Load application configuration.
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// 2. Connect to PostgreSQL.
	dbPool, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// 3. Close database connections when main exits.
	defer dbPool.Close()

	log.Println("Successfully connected to PostgreSQL")

	// 4. Initialize PostgreSQL repositories and application services.
	productRepository := repository.NewPostgresProductRepository(dbPool)
	productService := service.NewProductService(productRepository)

	categoryRepository := repository.NewPostgresCategoryRepository(dbPool)
	categoryService := service.NewCategoryService(categoryRepository)

	stockRepository := repository.NewPostgresStockRepository(dbPool)
	stockService := service.NewStockService(stockRepository)

	router := routes.Setup(productService, categoryService, stockService)

	// 5. Configure the HTTP server with timeouts so slow or stuck
	// clients cannot hold connections open forever.
	server := &http.Server{
		Addr:              ":8080",
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,  // time allowed to send request headers
		ReadTimeout:       10 * time.Second, // time allowed to send the whole request
		WriteTimeout:      15 * time.Second, // time allowed to produce the response
		IdleTimeout:       60 * time.Second, // how long keep-alive connections may sit idle
	}

	log.Println("Inventory API running at http://localhost:8080")

	if err := server.ListenAndServe(); err != nil {
		log.Printf("HTTP server stopped: %v", err)
	}
}
