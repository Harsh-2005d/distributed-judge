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
	initCmd := exec.Command("isolate", "--cg", "-b", strconv.Itoa(boxID), "--init")
	out, err := initCmd.CombinedOutput()
	if err != nil {
		return model.Result{}, fmt.Errorf("%w: %s", err, out)
	}
	workDir := strings.TrimSpace(string(out))
	fmt.Println(workDir)
	defer exec.Command("isolate", "--cg", "-b", strconv.Itoa(boxID), "--cleanup").Run()

	boxDir := filepath.Join(workDir, "box")
	fmt.Println(boxDir)
	if codeFile != "" {
		os.WriteFile(filepath.Join(boxDir, codeFile), []byte(code), 0644)
	}

	if stdin != "" {
		os.WriteFile(filepath.Join(workDir, "stdin.txt"), []byte(stdin), 0644)
	}

	if len(compileCmd) > 0 {
		args := append([]string{"--cg", "-s", "-b", strconv.Itoa(boxID), "--run", "--"}, compileCmd...)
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

	if timeLimit < 0.5 {
		timeLimit = 0.5
	}

	metaFile, err := os.CreateTemp("", "meta-*.txt")
	if err != nil {
		return model.Result{}, err
	}
	metadataFile := metaFile.Name()
	metaFile.Close()
	defer os.Remove(metadataFile)

	args := append([]string{
		"--cg",
		"-s",
		"-b", strconv.Itoa(boxID),
		"-M", metadataFile,
		"--stderr-to-stdout", // Routes user's code errors to outBuf
		"-t", fmt.Sprintf("%.3f", timeLimit),
		"-w", fmt.Sprintf("%.3f", timeLimit+2.0),
		"-m", strconv.Itoa(memoryLimitKB),
		"--run",
		"--", // CRITICAL: Separates isolate flags from the sandbox command
	}, runCmd...)

	cmd := exec.CommandContext(ctx, "isolate", args...)
	fmt.Printf("DEBUG CMD: %s\n", cmd.String())

	if stdin != "" {
		if f, err := os.Open(filepath.Join(workDir, "stdin.txt")); err == nil {
			defer f.Close()
			cmd.Stdin = f
		}
	}

	var outBuf bytes.Buffer
	var errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf // Captures isolate's own system/crash errors

	runErr := cmd.Run()

	// Print full diagnostics to your console if isolate fails
	if runErr != nil || errBuf.Len() > 0 {
		fmt.Printf("ISOLATE RUN_ERR: %v\n", runErr)
		fmt.Printf("ISOLATE STDERR: %s\n", errBuf.String())
	}

	metaBytes, _ := os.ReadFile(metadataFile)
	meta := parseMetadata(string(metaBytes))

	// Isolate writes internal failure reasons to 'message' in the metadata
	if msg, exists := meta["message"]; exists && msg != "" {
		fmt.Printf("ISOLATE META MESSAGE: %s\n", msg)
	}

	exitCode := 0
	if meta["exitcode"] != "" {
		exitCode, _ = strconv.Atoi(meta["exitcode"])
	} else if e, ok := runErr.(*exec.ExitError); ok {
		exitCode = e.ExitCode()
	}

	if (meta["status"] == "SG" && meta["exitsig"] == "9") || meta["status"] == "XX" {
		exitCode = 137
	}

	if meta["status"] == "TO" {
		runErr = context.DeadlineExceeded
	} else if meta["status"] == "RE" || meta["status"] == "SG" {
		if runErr == nil {
			runErr = fmt.Errorf("runtime error")
		}
	}

	return model.Result{
		Stdout:   outBuf.String(),
		Stderr:   errBuf.String(), // Return it here so your worker can log it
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
