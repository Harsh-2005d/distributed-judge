package worker

import (
	"context"
	"log"

	"github.com/go-gateway/internal/executor"
	"github.com/go-gateway/internal/model"
	"github.com/go-gateway/internal/queue"
	"github.com/go-gateway/internal/store"
	"github.com/google/uuid"
)

type Worker struct {
	store *store.Store
	queue *queue.Queue
}

func New(s *store.Store, q *queue.Queue) *Worker {
	return &Worker{store: s, queue: q}
}

func (w *Worker) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
			job, err := w.queue.Pop(ctx)
			if err != nil {
				if ctx.Err() != nil {
					return // clean shutdown
				}
				log.Printf("queue pop error: %v", err)
				continue
			}
			go w.process(ctx, job)
		}
	}
}

func (w *Worker) process(ctx context.Context, job *model.Job) {
	id, err := uuid.Parse(job.SubmissionID)
	if err != nil {
		log.Printf("invalid submission id %s: %v", job.SubmissionID, err)
		return
	}

	// Mark as running
	if err := w.store.UpdateVerdict(ctx, id, "running", "", ""); err != nil {
		log.Printf("failed to mark running %s: %v", id, err)
		return
	}

	exec, err := executor.Get(job.Language)
	if err != nil {
		w.store.UpdateVerdict(ctx, id, "internal_error", "", err.Error())
		return
	}

	result, runErr := exec.Run(ctx, job)

	switch {
	case runErr == context.DeadlineExceeded:
		w.store.UpdateVerdict(ctx, id, "tle", "", "time limit exceeded")
	case result.ExitCode == 137:
		w.store.UpdateVerdict(ctx, id, "mle", "", "memory limit exceeded")
	case runErr != nil:
		msg := result.Stdout
		if msg == "" {
			msg = runErr.Error()
		}

		w.store.UpdateVerdict(
			ctx,
			id,
			"runtime_error",
			msg,
			"",
		)
	default:
		w.store.UpdateVerdict(ctx, id, "ok", result.Stdout, "")
	}

	log.Printf("submission %s → %s", id, verdictFromResult(runErr, result.ExitCode))
}

func verdictFromResult(err error, exitCode int) string {
	if err == context.DeadlineExceeded {
		return "tle"
	}
	if exitCode == 137 {
		return "mle"
	}
	if err != nil {
		return "runtime_error"
	}
	return "ok"
}
