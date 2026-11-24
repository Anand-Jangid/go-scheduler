package executor

import (
	"context"

	"github.com/Anand-Jangid/go-scheduler/internal/model"
)

type JobExecutor interface {
	Execute(ctx context.Context, job model.Job) error
}