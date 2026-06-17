package sandbox

import (
	"bytes"
	"context"
	"os/exec"
	"time"

	"github.com/go-gateway/internal/model"
)

// RunFile executes `bin file...` with a timeout and captures stdout/stderr.
func RunFile(bin string, args []string, timeout time.Duration) (model.Result, error) {
	// context act as time limit enforcer
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, bin, args...)
	// memory pointer to write data
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	if ctx.Err() == context.DeadlineExceeded {
		return model.Result{}, context.DeadlineExceeded
	}

	return model.Result{
		Stdout: stdout.String(),
		Stderr: stderr.String(),
	}, err
}
