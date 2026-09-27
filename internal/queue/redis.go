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
	res, err := q.client.BRPop(ctx, time.Second, SubmissionsKey).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil
		}
		return nil, err
	}

	var job model.Job
	if err := json.Unmarshal([]byte(res[1]), &job); err != nil {
		return nil, err
	}

	return &job, nil
}
