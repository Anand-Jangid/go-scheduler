package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("GET /health", healthHandler)
	err := http.ListenAndServe(":8080", nil)
	fmt.Println("Server starting on port: 8080")
	if err != nil {
		log.Fatal(err)
	}
}


func healthHandler(w http.ResponseWriter, r *http.Request){
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Scheduler service is healthy"))
}