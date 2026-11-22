package main

import (
	"context"
	"log"
	"net/http"
	"os"

	db "github.com/Anand-Jangid/go-scheduler/db/sqlc"
	"github.com/Anand-Jangid/go-scheduler/internal/database"
	"github.com/Anand-Jangid/go-scheduler/internal/handler"
	"github.com/Anand-Jangid/go-scheduler/internal/repository"
	"github.com/Anand-Jangid/go-scheduler/internal/service"
)

func main() {
	ctx := context.Background()

	databaseURL := os.Getenv("DB_URL")
	if databaseURL == "" {
		log.Fatalf("DB_URL is required")
	}

	dbPool, err := database.NewPostgresPool(ctx, databaseURL)
	if err != nil {
		log.Fatalf("Error in connecting DB: %v", err)
	}
	defer dbPool.Close()

	queries := db.New(dbPool)

	repo := repository.NewPostgresJobRepository(queries)
	jobService := service.NewJobService(repo)
	jobHandler := handler.NewJobHandler(jobService)

	mux := http.NewServeMux()

	mux.HandleFunc("/health", handler.HealthHandler)
	mux.HandleFunc("POST /jobs", jobHandler.CreateJob)
	mux.HandleFunc("GET /jobs", jobHandler.GetAllJobs)
	mux.HandleFunc("GET /jobs/{id}", jobHandler.GetJob)
	mux.HandleFunc("DELETE /jobs/{id}", jobHandler.DeleteJob)
	
	log.Println("Server starting on port 8080")
	
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
