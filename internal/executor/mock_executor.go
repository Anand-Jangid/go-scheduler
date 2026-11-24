package executor

import (
	"context"
	"errors"
	"log"

	"github.com/Anand-Jangid/go-scheduler/internal/model"
)

type MockExecutor struct {}


func (e *MockExecutor) Execute(ctx context.Context, job model.Job) error {
	log.Printf("Executing job: %s", job.Id)

	if job.Name == "fail" {
		return errors.New("Simulate failed job execution")
	}
	return nil
}