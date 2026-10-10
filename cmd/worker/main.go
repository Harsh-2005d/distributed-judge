package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/go-gateway/internal/executor"
	"github.com/go-gateway/internal/queue"
	"github.com/go-gateway/internal/store"
	"github.com/go-gateway/internal/worker"
	"github.com/go-gateway/pkg/config"
	"github.com/go-gateway/pkg/storage/local"
	s3storage "github.com/go-gateway/pkg/storage/s3"
)

func main() {
	cfg := config.Load()

	// ── Storage Provider ──────────────────────────────────────────────────────
	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer stop()

	switch cfg.StorageBackend {
	case "s3":
		if cfg.S3BucketName == "" {
			log.Fatalf("S3_BUCKET_NAME must be set when STORAGE_BACKEND=s3")
		}
		p, err := s3storage.New(ctx, cfg.S3BucketName, cfg.AWSRegion)
		if err != nil {
			log.Fatalf("failed to initialize S3 storage provider: %v", err)
		}
		executor.SetProvider(p)
		log.Printf("storage backend: S3 (bucket=%s, region=%s)", cfg.S3BucketName, cfg.AWSRegion)
	default: // "local"
		executor.SetProvider(local.New())
		log.Printf("storage backend: local filesystem")
	}
	// ─────────────────────────────────────────────────────────────────────────

	db, err := store.New(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect to postgres: %v", err)
	}

	q, err := queue.New(cfg.RedisURL)
	if err != nil {
		log.Fatalf("failed to connect to redis: %v", err)
	}

	go func() {
		<-ctx.Done()
		log.Printf("SIGNAL RECEIVED: %v", ctx.Err())
	}()

	w := worker.New(db, q, cfg.MaxWorkers, cfg.WorkerId)
	log.Println("worker started, waiting for jobs...")
	w.Run(ctx)
	log.Println("worker shut down cleanly")
}
