package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/Anand-Jangid/go-scheduler/internal/handler"
)

func main() {
	http.HandleFunc("GET /health", handler.HealthHandler)
	err := http.ListenAndServe(":8080", nil)
	fmt.Println("Server starting on port: 8080")
	if err != nil {
		log.Fatal(err)
	}
}
