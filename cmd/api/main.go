package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/houssam-mirrou/task-api/internal/config"
	"github.com/houssam-mirrou/task-api/internal/db"
	httpHandler "github.com/houssam-mirrou/task-api/internal/handler/http"
	postgresRepo "github.com/houssam-mirrou/task-api/internal/repository/postgres"
	"github.com/houssam-mirrou/task-api/internal/service"
)

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := db.NewPostgresPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	taskRepo := postgresRepo.NewTaskRepository(pool)
	taskService := service.NewTaskService(taskRepo)
	taskHandler := httpHandler.NewTaskHandler(taskService)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", httpHandler.HealthHandler)
	taskHandler.RegisterRoutes(mux)

	log.Println("server is running on", cfg.HTTPAddr)

	err = http.ListenAndServe(cfg.HTTPAddr, mux)
	if err != nil {
		log.Fatal(err)
	}
}
