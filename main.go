package main
// test comment
import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	db "github.com/Anand-Jangid/go-scheduler/db/sqlc"
	"github.com/Anand-Jangid/go-scheduler/internal/database"
	"github.com/Anand-Jangid/go-scheduler/internal/executor"
	"github.com/Anand-Jangid/go-scheduler/internal/handler"
	"github.com/Anand-Jangid/go-scheduler/internal/repository"
	"github.com/Anand-Jangid/go-scheduler/internal/service"
	"github.com/Anand-Jangid/go-scheduler/internal/worker"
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


	jobExecutor := &executor.MockExecutor{}

	processor := worker.NewProcessor(jobExecutor, repo, 5 * time.Second, time.Hour)

	jobWorker := worker.NewWorker(repo, processor, 5, 5, 2*time.Second)
	
	ctx, stop := signal.NotifyContext(
	    context.Background(),
	    os.Interrupt,
	    syscall.SIGTERM,
	)
	defer stop()
	
	go func() {
	    if err := jobWorker.Run(ctx); err != nil {
	        log.Printf("Worker exited: %v", err)
	    }
	}()
	
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)

	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal(err)
	}
}
