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
	if err := w.store.UpdateVerdict(ctx, id, "running", nil, nil, nil); err != nil {
		log.Printf("failed to mark running %s: %v", id, err)
		return
	}

	exec, err := executor.Get(job.Language)
	if err != nil {
		errStr := err.Error()
		w.store.UpdateVerdict(ctx, id, "failed", ptr("internal_error"), nil, &errStr)
		return
	}

	result, runErr := exec.Run(ctx, job)

	switch {
	case runErr == context.DeadlineExceeded:
		tle := "time limit exceeded"
		w.store.UpdateVerdict(ctx, id, "completed", ptr("time_limit_exceeded"), nil, &tle)
	case result.ExitCode == 137:
		mle := "memory limit exceeded"
		w.store.UpdateVerdict(ctx, id, "completed", ptr("memory_limit_exceeded"), nil, &mle)
	case runErr != nil:
		msg := result.Stdout
		if msg == "" {
			msg = runErr.Error()
		}
		w.store.UpdateVerdict(
			ctx,
			id,
			"completed",
			ptr("runtime_error"),
			nil,
			&msg,
		)
	default:
		w.store.UpdateVerdict(ctx, id, "completed", ptr("accepted"), ptr(result.Stdout), nil)
	}

	log.Printf("submission %s → %s", id, verdictFromResult(runErr, result.ExitCode))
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
