package executor

import (
	"os"
	"path/filepath"
	"time"

	"github.com/go-gateway/internal/model"
	"github.com/go-gateway/internal/sandbox"
)

// declare a type pythonExec
type PythonExecutor struct {
	Image   string
	Timeout time.Duration
}

// return a python exec
func NewPythonExecutor() *PythonExecutor {
	return &PythonExecutor{
		Timeout: 20 * time.Second, // a bit more, container startup adds overhead
		Image:   "python:3.11-slim",
	}
}

// Run method of the python exec
func (p *PythonExecutor) Run(code string) (model.Result, error) {
	tmpDir, err := os.MkdirTemp("", "exec-")
	if err != nil {
		return model.Result{}, err
	}
	defer os.RemoveAll(tmpDir)

	filePath := filepath.Join(tmpDir, "main.py")
	if err := os.WriteFile(filePath, []byte(code), 0644); err != nil {
		return model.Result{}, err
	}

	return sandbox.RunInContainer(
		p.Image,
		tmpDir,
		[]string{"python3", "/sandbox/main.py"},
		p.Timeout,
	)
}
