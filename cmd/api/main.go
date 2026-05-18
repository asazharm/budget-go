package main

import (
	"budget-app-api-fs/internal/category"
	"budget-app-api-fs/internal/config"
	"budget-app-api-fs/internal/database"
	"budget-app-api-fs/internal/response"
	"budget-app-api-fs/internal/transaction"
	"context"
	"log"
	"net/http"
)

func main() {
    ctx := context.Background()

    cfg := config.Load()

    db, err := database.NewPostgres(ctx, cfg.DatabaseURL)
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

	log.Println("connected to postgres")

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler)

	transactionRepository := transaction.NewRepository()
	transactionService := transaction.NewService(transactionRepository)
	transactionHandler := transaction.NewHandler(transactionService)

	transaction.RegisterRoutes(mux, transactionHandler)

	categoryRepository := category.NewRepository(db)
	categoryService := category.NewService(categoryRepository)
	categoryHandler := category.NewHandler(categoryService)

	category.RegisterRoutes(mux, categoryHandler)

	log.Println("server started :8080")

	err = http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatal(err)
	}
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	response.JSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}
