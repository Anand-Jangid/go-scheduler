package main

import (
	"log"
	"net/http"

	"github.com/Anand-Jangid/go-scheduler/internal/handler"
	"github.com/Anand-Jangid/go-scheduler/internal/repository"
	"github.com/Anand-Jangid/go-scheduler/internal/service"
)

func main() {
	repo := repository.NewMemoryRepository()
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
