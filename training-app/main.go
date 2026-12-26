package main

import (
	"net/http"

	"github.com/gorilla/mux"

	"training-app/db/postgres"
	"training-app/handlers"
	"training-app/middleware"
	"training-app/services"
	"training-app/utils"
)

func main() {
	logger := utils.NewLogger()
	config := utils.LoadConfig()

	store, err := postgres.New(config)
	if err != nil {
		logger.Fatalf("connect to PostgreSQL: %v", err)
	}
	defer store.Close()

	productService := services.NewProductService(store)
	productHandler := handlers.NewProductHandler(productService)

	router := mux.NewRouter()
	router.Use(middleware.RequestLogger(logger))
	router.Use(middleware.RecoverPanic(logger))
	handlers.RegisterProductRoutes(router, productHandler)

	logger.Println("HTTP server listening on :8080")
	if err := http.ListenAndServe(":8080", router); err != nil {
		logger.Fatalf("HTTP server stopped: %v", err)
	}
}
