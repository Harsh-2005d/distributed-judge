package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/go-gateway/internal/queue"
	"github.com/go-gateway/internal/store"
	"github.com/go-gateway/internal/worker"
	"github.com/go-gateway/pkg/config"
)

func main() {
	cfg := config.Load()

	db, err := store.New(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect to postgres: %v", err)
	}

	q, err := queue.New(cfg.RedisURL)
	if err != nil {
		log.Fatalf("failed to connect to redis: %v", err)
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer stop()

	go func() {
		<-ctx.Done()
		log.Printf("SIGNAL RECEIVED: %v", ctx.Err())
	}()

	w := worker.New(db, q)
	log.Println("worker started, waiting for jobs...")
	w.Run(ctx)
	log.Println("worker shut down cleanly")
}
