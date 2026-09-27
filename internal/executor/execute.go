package executor

import (
	"context"
	"fmt"
	"hash/fnv"

	"github.com/go-gateway/internal/model"
	"github.com/go-gateway/internal/sandbox"
)

type Language struct {
	name       string
	compileCmd []string
	runCmd     []string
	sourceFile string
}

func Run(ctx context.Context, job *model.Job) (model.Result, error) {
	lang, ok := registry[job.Language]
	if !ok {
		return model.Result{}, fmt.Errorf("unsupported language: %s", job.Language)
	}

	boxID := getBoxID(job.SubmissionID)

	return sandbox.RunInIsolate(
		ctx,
		boxID,
		lang.compileCmd,
		lang.runCmd,
		"",
		job.Code,
		lang.sourceFile,
		job.TimeLimit,
		job.MemoryLimit,
	)
}

func getBoxID(id string) int {
	h := fnv.New32a()
	_, _ = h.Write([]byte(id))
	return int(h.Sum32() % 999)
}
