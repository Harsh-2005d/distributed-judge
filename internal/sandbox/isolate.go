package sandbox

import (
	"bytes"
	"context"
	"fmt"
	"io"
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
	fmt.Printf("DEBUG WORKDIR: %s\n", workDir)

	defer exec.Command("isolate", "--cg", "-b", strconv.Itoa(boxID), "--cleanup").Run()

	boxDir := filepath.Join(workDir, "box")
	fmt.Printf("DEBUG BOXDIR: %s\n", boxDir)

	if codeFile != "" {
		os.WriteFile(filepath.Join(boxDir, codeFile), []byte(code), 0644)
	}

	if stdin != "" {
		os.WriteFile(filepath.Join(workDir, "stdin.txt"), []byte(stdin), 0644)
	}
	ldSrc, err := os.Open("/usr/bin/ld.bfd")
	if err != nil {
		return model.Result{}, fmt.Errorf("open ld.bfd: %w", err)
	}
	defer ldSrc.Close()

	ldDstPath := filepath.Join(boxDir, "ld")
	ldDst, err := os.OpenFile(
		ldDstPath,
		os.O_CREATE|os.O_WRONLY|os.O_TRUNC,
		0755,
	)
	if err != nil {
		return model.Result{}, fmt.Errorf("create sandbox ld: %w", err)
	}

	if _, err := io.Copy(ldDst, ldSrc); err != nil {
		ldDst.Close()
		return model.Result{}, fmt.Errorf("copy ld.bfd: %w", err)
	}

	if err := ldDst.Close(); err != nil {
		return model.Result{}, fmt.Errorf("close sandbox ld: %w", err)
	}

	if len(compileCmd) > 0 {
		// Added '-p' to allow g++ to fork sub-processes like cc1plus
		args := append([]string{"--cg", "-s", "-b", strconv.Itoa(boxID), "-p", "-E", "PATH", "--run", "--"}, compileCmd...)
		cmd := exec.CommandContext(ctx, "isolate", args...)
		fmt.Printf("DEBUG COMPILE CMD: %s\n", cmd.String())

		var compileOut bytes.Buffer
		cmd.Stdout = &compileOut
		cmd.Stderr = &compileOut
		if err := cmd.Run(); err != nil {
			fmt.Printf("DEBUG COMPILE ERROR: %v\nDEBUG COMPILE OUTPUT:\n%s\n", err, compileOut.String())
			return model.Result{
				Stdout:   compileOut.String(),
				ExitCode: 1,
			}, err
		}
		fmt.Printf("DEBUG COMPILE SUCCESS OUTPUT:\n%s\n", compileOut.String())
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
		"-E", "PATH",
		"-M", metadataFile,
		"--stderr-to-stdout",
		"-t", fmt.Sprintf("%.3f", timeLimit),
		"-w", fmt.Sprintf("%.3f", timeLimit+2.0),
		"-m", strconv.Itoa(memoryLimitKB),
		"--run",
		"--",
	}, runCmd...)

	cmd := exec.CommandContext(ctx, "isolate", args...)
	fmt.Printf("DEBUG RUN CMD: %s\n", cmd.String())

	if stdin != "" {
		if f, err := os.Open(filepath.Join(workDir, "stdin.txt")); err == nil {
			defer f.Close()
			cmd.Stdin = f
		}
	}

	var outBuf bytes.Buffer
	var errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf

	runErr := cmd.Run()

	fmt.Printf("DEBUG RUN STDERR: %s\n", errBuf.String())
	fmt.Printf("DEBUG RUN STDOUT: %s\n", outBuf.String())
	fmt.Printf("DEBUG RUN ERR: %v\n", runErr)

	metaBytes, _ := os.ReadFile(metadataFile)
	fmt.Printf("DEBUG META FILE:\n%s\n", string(metaBytes))

	meta := parseMetadata(string(metaBytes))

	if msg, exists := meta["message"]; exists && msg != "" {
		fmt.Printf("DEBUG ISOLATE MESSAGE: %s\n", msg)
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
		Stderr:   errBuf.String(),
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
