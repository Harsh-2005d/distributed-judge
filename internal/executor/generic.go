package executor

import (
	"context"
	"hash/fnv"

	"github.com/go-gateway/internal/model"
	"github.com/go-gateway/internal/sandbox"
)

type Language struct {
	Name       string
	CompileCmd []string
	RunCmd     []string
	SourceFile string
}

type GenericExecutor struct {
	Lang Language
}

func NewGenericExecutor(lang Language) *GenericExecutor {
	return &GenericExecutor{Lang: lang}
}

func (e *GenericExecutor) Run(ctx context.Context, job *model.Job) (model.Result, error) {
	h := fnv.New32a()
	h.Write([]byte(job.SubmissionID))
	boxID := int(h.Sum32() % 999)

	return sandbox.RunInIsolate(
		ctx,
		boxID,
		e.Lang.CompileCmd,
		e.Lang.RunCmd,
		"", // stdin
		job.Code,
		e.Lang.SourceFile,
		job.TimeLimit,
		job.MemoryLimit,
	)
}
