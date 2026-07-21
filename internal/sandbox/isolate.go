package sandbox

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/go-gateway/internal/model"
)

// RunInIsolate executes a command inside the isolate sandbox.
func RunInIsolate(ctx context.Context, boxID int, cmd []string, stdin string, timeLimit time.Duration, memoryLimitKB int) (model.Result, error) {
	// Initialize sandbox
	initCmd := exec.Command("isolate", "--cg", "-b", strconv.Itoa(boxID), "--init")
	out, err := initCmd.Output()
	if err != nil {
		return model.Result{}, fmt.Errorf("isolate init failed: %w", err)
	}
	workDir := strings.TrimSpace(string(out))

	defer func() {
		exec.Command("isolate", "--cg", "-b", strconv.Itoa(boxID), "--cleanup").Run()
	}()

	// Write stdin if provided
	stdinFile := filepath.Join(workDir, "stdin.txt")
	if stdin != "" {
		if err := os.WriteFile(stdinFile, []byte(stdin), 0644); err != nil {
			return model.Result{}, fmt.Errorf("failed to write stdin: %w", err)
		}
	}

	metadataFile := filepath.Join(workDir, "metadata.txt")

	// Prepare isolate arguments
	args := []string{
		"--cg", "-s",
		"-b", strconv.Itoa(boxID),
		"-M", metadataFile,
		"--stderr-to-stdout",
		"-t", fmt.Sprintf("%.2f", timeLimit.Seconds()),
		"-w", fmt.Sprintf("%.2f", (timeLimit + 2*time.Second).Seconds()),
		"--cg-timing",
		"-m", strconv.Itoa(memoryLimitKB),
		"--run",
		"--",
	}
	args = append(args, cmd...)

	runCmd := exec.CommandContext(ctx, "isolate", args...)
	
	if stdin != "" {
		stdinFd, err := os.Open(stdinFile)
		if err == nil {
			runCmd.Stdin = stdinFd
			defer stdinFd.Close()
		}
	}
	
	var stdout bytes.Buffer
	runCmd.Stdout = &stdout
	// Stderr is redirected to stdout by isolate (--stderr-to-stdout)
	
	runErr := runCmd.Run()
	
	// Read metadata
	metaBytes, _ := os.ReadFile(metadataFile)
	meta := parseMetadata(string(metaBytes))

	exitCode := 0
	if meta["exitcode"] != "" {
		exitCode, _ = strconv.Atoi(meta["exitcode"])
	} else if exitErr, ok := runErr.(*exec.ExitError); ok {
		exitCode = exitErr.ExitCode()
	}

	// Check time limit
	if meta["status"] == "TO" || ctx.Err() == context.DeadlineExceeded {
		return model.Result{ExitCode: -1}, context.DeadlineExceeded
	}

	// Check memory limit or OOM
	if (meta["status"] == "SG" && meta["exitsig"] == "9") || meta["status"] == "XX" {
		exitCode = 137
	}

	return model.Result{
		Stdout:   stdout.String(),
		Stderr:   "", // redirected to stdout
		ExitCode: exitCode,
	}, runErr
}

func parseMetadata(data string) map[string]string {
	meta := make(map[string]string)
	lines := strings.Split(data, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) == 2 {
			meta[parts[0]] = parts[1]
		}
	}
	return meta
}
