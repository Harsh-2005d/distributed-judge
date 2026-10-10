package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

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
	workerId   int
}

func New(s *store.Store, q *queue.Queue, maxw int, workerId int) *Worker {
	return &Worker{store: s, queue: q, maxWorkers: maxw, workerId: workerId}
}

func (w *Worker) Run(ctx context.Context) {
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		w.startRecoveryLoop(ctx)
	}()

	for i := 0; i < w.maxWorkers; i++ {
		wg.Add(1)
		slotID := i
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

				w.process(ctx, job, slotID)
			}
		}()
	}

	wg.Wait()
}

var boxCounter uint32

func getBoxID(workerID, slotID, maxWorkers int) int {
	return (workerID-1)*maxWorkers + slotID + 1
}

func (w *Worker) process(ctx context.Context, job *model.Job, slotID int) {
	id, err := uuid.Parse(job.SubmissionID)
	if err != nil {
		return
	}

	if err := w.store.UpdateVerdict(ctx, id, "running", nil, nil, nil); err != nil {
		log.Printf("failed to mark submission %s as running: %v", id, err)
		return
	}
	boxId := getBoxID(w.workerId, slotID, w.maxWorkers)
	result, runErr := executor.Run(ctx, job, boxId)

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
	w.queue.Finish(ctx, job)
	log.Printf("submission %s → %s", id, status)
}

func (w *Worker) startRecoveryLoop(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.recoverStuckJobs(ctx)
		}
	}
}

func (w *Worker) recoverStuckJobs(ctx context.Context) {
	items, err := w.queue.GetProcessingJobs(ctx)
	if err != nil {
		log.Printf("recovery: failed to get processing jobs: %v", err)
		return
	}

	for _, item := range items {
		var job model.Job
		if err := json.Unmarshal([]byte(item), &job); err != nil {
			log.Printf("recovery: failed to unmarshal job: %v", err)
			continue
		}

		id, err := uuid.Parse(job.SubmissionID)
		if err != nil {
			continue
		}

		sub, err := w.store.GetSubmission(ctx, id)
		if err != nil {
			log.Printf("recovery: failed to get submission %s: %v", id, err)
			continue
		}

		if sub.Status == "completed" {
			w.queue.RemoveFromProcessing(ctx, item)
			continue
		}

		if time.Since(sub.UpdatedAt) > 5*time.Minute {
			log.Printf("recovery: requeuing stuck job %s", id)

			if err := w.store.ResetToQueued(ctx, id); err != nil {
				log.Printf("recovery: failed to reset status for %s: %v", id, err)
				continue
			}

			if err := w.queue.Requeue(ctx, item); err != nil {
				log.Printf("recovery: failed to requeue %s: %v", id, err)
			}
		}
	}
}
func ptr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
