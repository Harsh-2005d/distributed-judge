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

	"github.com/go-gateway/internal/model"
)

// RunInIsolate compiles (if needed) and runs a program inside a single isolate sandbox.
func RunInIsolate(
	ctx context.Context,
	boxID int,
	compileCmd []string,
	runCmd []string,
	stdin string,
	code string,
	codeFile string,
	timeLimit float64,
	memoryLimitKB int,
) (model.Result, error) {

	// Initialize sandbox
	initCmd := exec.Command("isolate", "--cg", "-b", strconv.Itoa(boxID), "--init")
	out, err := initCmd.CombinedOutput()
	if err != nil {
		return model.Result{}, fmt.Errorf("isolate init failed: %w\n%s", err, out)
	}
	workDir := strings.TrimSpace(string(out))

	defer exec.Command("isolate", "--cg", "-b", strconv.Itoa(boxID), "--cleanup").Run()

	boxDir := filepath.Join(workDir, "box")

	// Write source code
	if code != "" && codeFile != "" {
		if err := os.WriteFile(filepath.Join(boxDir, codeFile), []byte(code), 0644); err != nil {
			return model.Result{}, err
		}
	}

	// Write stdin
	stdinFile := filepath.Join(workDir, "stdin.txt")
	if stdin != "" {
		if err := os.WriteFile(stdinFile, []byte(stdin), 0644); err != nil {
			return model.Result{}, err
		}
	}

	// Compile
	if len(compileCmd) > 0 {
		args := []string{
			"--cg",
			"-s",
			"-b", strconv.Itoa(boxID),
			"--run",
			"--",
		}
		args = append(args, compileCmd...)

		cmd := exec.CommandContext(ctx, "isolate", args...)

		var compileOut bytes.Buffer
		cmd.Stdout = &compileOut
		cmd.Stderr = &compileOut

		if err := cmd.Run(); err != nil {
			return model.Result{
				Stdout:   compileOut.String(),
				ExitCode: 1,
			}, err
		}
	}
	// Execute

	metadataFile := filepath.Join(workDir, "metadata.txt")

	args := []string{
		"--cg",
		"-s",
		"-b", strconv.Itoa(boxID),
		"-M", metadataFile,
		"--stderr-to-stdout",
		"-t", fmt.Sprintf("%.2f", timeLimit),
		"-w", fmt.Sprintf("%.2f", timeLimit+2),
		"-m", strconv.Itoa(memoryLimitKB),
		"--run",
		"--",
	}
	args = append(args, runCmd...)

	cmd := exec.CommandContext(ctx, "isolate", args...)

	if stdin != "" {
		f, err := os.Open(stdinFile)
		if err == nil {
			defer f.Close()
			cmd.Stdin = f
		}
	}

	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	fmt.Printf("Run: isolate %v\n", args)
	runErr := cmd.Run()
	metaBytes, _ := os.ReadFile(metadataFile)
	meta := parseMetadata(string(metaBytes))

	exitCode := 0
	if meta["exitcode"] != "" {
		exitCode, _ = strconv.Atoi(meta["exitcode"])
	} else if e, ok := runErr.(*exec.ExitError); ok {
		exitCode = e.ExitCode()
	}

	if meta["status"] == "TO" || ctx.Err() == context.DeadlineExceeded {
		return model.Result{ExitCode: -1}, context.DeadlineExceeded
	}

	if (meta["status"] == "SG" && meta["exitsig"] == "9") || meta["status"] == "XX" {
		exitCode = 137
	}

	return model.Result{
		Stdout:   stdout.String(),
		Stderr:   "",
		ExitCode: exitCode,
	}, runErr
}

func parseMetadata(data string) map[string]string {
	meta := make(map[string]string)
	for _, line := range strings.Split(data, "\n") {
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
