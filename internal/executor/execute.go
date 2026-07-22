package executor

import (
	"context"

	"github.com/go-gateway/internal/model"
)

// interface: abstraction of a struct
// every var of type Executor must have a run func with exact sign
type Executor interface {
	Run(ctx context.Context, job *model.Job) (model.Result, error)
}
