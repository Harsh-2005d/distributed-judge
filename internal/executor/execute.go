package executor

import (
	"context"
	"fmt"
	"sync/atomic"

	"github.com/go-gateway/internal/model"
	"github.com/go-gateway/internal/sandbox"
	"github.com/go-gateway/pkg/storage"
)

type Language struct {
	name       string
	compileCmd []string
	runCmd     []string
	sourceFile string
}

// provider is the package-level storage provider, injected at startup.
var provider storage.Provider

// SetProvider configures the storage backend used by the executor.
// Must be called before any calls to Run.
func SetProvider(p storage.Provider) {
	provider = p
}

func Run(ctx context.Context, job *model.Job) (model.Result, error) {
	if provider == nil {
		return model.Result{Verdict: "Internal Error"}, fmt.Errorf("no storage provider configured")
	}

	lang, ok := registry[job.Language]
	if !ok {
		return model.Result{}, fmt.Errorf("unsupported language: %s", job.Language)
	}

	boxID := getBoxID(job.SubmissionID)

	testCases, err := provider.GetTestCases(ctx, job.TestCaseFileKey)
	if err != nil {
		return model.Result{Verdict: "Internal Error"}, fmt.Errorf("failed to load test cases (key: '%s'): %w", job.TestCaseFileKey, err)
	}

	if len(testCases) == 0 {
		return model.Result{Verdict: "Internal Error"}, fmt.Errorf("no test cases found for key '%s'", job.TestCaseFileKey)
	}

	return sandbox.RunTestCasesInIsolate(
		ctx,
		boxID,
		lang.compileCmd,
		lang.runCmd,
		testCases,
		job.Code,
		lang.sourceFile,
		job.TimeLimit,
		job.MemoryLimit,
	)
}

var boxCounter uint32

func getBoxID(_ string) int {
	id := atomic.AddUint32(&boxCounter, 1)

	return int((id-1)%999) + 1
}
