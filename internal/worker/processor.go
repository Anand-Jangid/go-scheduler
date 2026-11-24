package worker

import (
	"github.com/Anand-Jangid/go-scheduler/internal/executor"
	"github.com/Anand-Jangid/go-scheduler/internal/repository"
)

type Processor struct {
	executor 		executor.JobExecutor
	repository 		repository.JobRepository
}

