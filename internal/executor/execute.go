package executor

import (
	"github.com/go-gateway/internal/model"
)

// interface: abstraction of a struct
// every var of type Executor must have a run func with exact sign
type Executor interface {
	Run(code string) (model.Result, error)
}
