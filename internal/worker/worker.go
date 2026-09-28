package worker

import (
	"context"
	"fmt"
	"log"
	"sync"

	"github.com/go-gateway/internal/executor"
	"github.com/go-gateway/internal/model"
	"github.com/go-gateway/internal/queue"
	"github.com/go-gateway/internal/store"
	"github.com/google/uuid"
)

type Worker struct {
	store      *store.Store
	queue      *queue.Queue
	maxWorkers int
}

func New(s *store.Store, q *queue.Queue, maxw int) *Worker {
	return &Worker{store: s, queue: q, maxWorkers: maxw}
}

func (w *Worker) Run(ctx context.Context) {
	var wg sync.WaitGroup

	for i := 0; i < w.maxWorkers; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for {
				job, err := w.queue.Pop(ctx)

				if err != nil {
					if ctx.Err() != nil {
						return
					}

					log.Printf("queue pop error: %v", err)
					continue
				}

				if job == nil {
					continue
				}

				w.process(ctx, job)
			}
		}()
	}

	wg.Wait()
}

func (w *Worker) process(ctx context.Context, job *model.Job) {
	id, err := uuid.Parse(job.SubmissionID)
	if err != nil {
		return
	}

	if err := w.store.UpdateVerdict(ctx, id, "running", nil, nil, nil); err != nil {
		log.Printf("failed to mark submission %s as running: %v", id, err)
		return
	}

	result, runErr := executor.Run(ctx, job)

	var status, msg string
	if runErr != nil {
		status = "internal_error"
		msg = runErr.Error()
		log.Printf("submission %s encountered internal error: %v", id, runErr)
	} else {
		switch result.Verdict {
		case "Accepted":
			status = "accepted"
		case "Wrong Answer":
			status = "wrong_answer"
		case "Time Limit Exceeded":
			status = "time_limit_exceeded"
		case "Memory Limit Exceeded":
			status = "memory_limit_exceeded"
		case "Runtime Error":
			status = "runtime_error"
		case "Compile Error":
			status = "compile_error"
		default:
			status = "internal_error"
			if result.Verdict != "" {
				status = result.Verdict
			}
		}

		if len(result.TestCases) > 0 {
			last := result.TestCases[len(result.TestCases)-1]
			if last.Verdict != "Accepted" {
				msg = fmt.Sprintf("Failed on test %d: %s\nStdout:\n%s\nStderr:\n%s", last.ID, last.Verdict, last.Stdout, last.Stderr)
			}
		} else {
			msg = result.Stdout
			if msg == "" {
				msg = result.Stderr
			}
		}
	}

	w.store.UpdateVerdict(ctx, id, "completed", ptr(status), ptr(result.Stdout), ptr(msg))
	log.Printf("submission %s → %s", id, status)
}
func ptr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
