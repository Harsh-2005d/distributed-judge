package main

import (
	"log"
	"net/http"

	"github.com/go-gateway/internal/api"
	"github.com/go-gateway/internal/queue"
	"github.com/go-gateway/internal/store"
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

	router := api.NewRouter(cfg, db, q)

	log.Printf("API listening on :%s", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, router); err != nil {
		log.Fatal(err)
	}
}
