package main

import (
	"log"
	"net/http"

	"github.com/Anand-Jangid/go-scheduler/internal/handler"
)

func main() {
	http.HandleFunc("GET /health", handler.HealthHandler)
	http.HandleFunc("POST /jobs", handler.CreateJobHandler)
	
	err := http.ListenAndServe(":8080", nil)
	log.Println("Server starting on port 8080")
	if err != nil {
		log.Fatal(err)
	}
}
