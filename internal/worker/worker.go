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
		return
	}

	w.store.UpdateVerdict(ctx, id, "running", nil, nil, nil)

	exec, err := executor.Get(job.Language)
	if err != nil {
		errStr := err.Error()
		w.store.UpdateVerdict(ctx, id, "failed", ptr("internal_error"), nil, &errStr)
		return
	}

	result, runErr := exec.Run(ctx, job)

	var status, msg string
	switch {
	case runErr == context.DeadlineExceeded:
		status = "time_limit_exceeded"
		msg = "time limit exceeded"
	case result.ExitCode == 137:
		status = "memory_limit_exceeded"
		msg = "memory limit exceeded"
	case runErr != nil || result.ExitCode != 0:
		status = "runtime_error"
		msg = result.Stdout
		if msg == "" {
			if runErr != nil {
				msg = runErr.Error()
			} else {
				msg = "runtime error"
			}
		}
	default:
		status = "accepted"
		msg = result.Stdout
	}

	w.store.UpdateVerdict(ctx, id, "completed", ptr(status), ptr(result.Stdout), ptr(msg))
	log.Printf("submission %s → %s (exit: %d)", id, status, result.ExitCode)
}
func ptr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func verdictFromResult(err error, exitCode int) string {
	if err == context.DeadlineExceeded {
		return "time_limit_exceeded"
	}
	if exitCode == 137 {
		return "memory_limit_exceeded"
	}
	if err != nil {
		return "runtime_error"
	}
	return "accepted"
}
