package queue

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/go-gateway/internal/model"
	"github.com/redis/go-redis/v9"
)

const SubmissionsKey = "submissions:queue"
const SubmissionsProcessingKey = "submissions:processing"

type Queue struct {
	client *redis.Client
}

func New(redisURL string) (*Queue, error) {
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, err
	}

	client := redis.NewClient(opts)

	if err := client.Ping(context.Background()).Err(); err != nil {
		return nil, err
	}

	return &Queue{client: client}, nil
}

func (q *Queue) Push(ctx context.Context, job model.Job) error {
	payload, err := json.Marshal(job)
	if err != nil {
		return err
	}
	return q.client.LPush(ctx, SubmissionsKey, payload).Err()
}

func (q *Queue) Pop(ctx context.Context) (*model.Job, error) {
	res, err := q.client.BLMove(ctx, SubmissionsKey, SubmissionsProcessingKey, "RIGHT", "LEFT", time.Second).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil
		}
		return nil, err
	}

	var job model.Job
	if err := json.Unmarshal([]byte(res), &job); err != nil {
		return nil, err
	}
	job.RawPayload = res

	return &job, nil
}

func (q *Queue) Finish(ctx context.Context, job *model.Job) error {
	return q.RemoveFromProcessing(ctx, job.RawPayload)
}

func (q *Queue) GetProcessingJobs(ctx context.Context) ([]string, error) {
	return q.client.LRange(ctx, SubmissionsProcessingKey, 0, -1).Result()
}

func (q *Queue) RemoveFromProcessing(ctx context.Context, payload string) error {
	return q.client.LRem(ctx, SubmissionsProcessingKey, 1, payload).Err()
}

func (q *Queue) Requeue(ctx context.Context, payload string) error {
	pipe := q.client.Pipeline()
	pipe.LRem(ctx, SubmissionsProcessingKey, 1, payload)
	pipe.LPush(ctx, SubmissionsKey, payload)
	_, err := pipe.Exec(ctx)
	return err
}
