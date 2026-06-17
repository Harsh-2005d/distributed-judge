package sandbox

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"time"

	"github.com/go-gateway/internal/model"
	"github.com/google/uuid"
)

func RunInContainer(image string, hostDir string, cmd []string, timeout time.Duration) (model.Result, error) {
	containerName := "exec-" + uuid.New().String()

	args := []string{
		"run", "--rm",
		"--name", containerName,
		"--network", "none",
		"--memory", "128m",
		"--cpus", "0.5",
		"--pids-limit", "64",
		"-v", fmt.Sprintf("%s:/sandbox:ro", hostDir),
		"-w", "/sandbox",
		image,
	}
	args = append(args, cmd...)

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	dockerCmd := exec.CommandContext(ctx, "docker", args...)

	var stdout, stderr bytes.Buffer
	dockerCmd.Stdout = &stdout
	dockerCmd.Stderr = &stderr

	err := dockerCmd.Run()

	exitCode := 0
	if exitErr, ok := err.(*exec.ExitError); ok {
		exitCode = exitErr.ExitCode()
	}

	if ctx.Err() == context.DeadlineExceeded {
		exec.Command("docker", "kill", containerName).Run()
		return model.Result{ExitCode: -1}, context.DeadlineExceeded
	}

	return model.Result{
		Stdout:   stdout.String(),
		Stderr:   stderr.String(),
		ExitCode: exitCode,
	}, err
}
