package api

import (
	"net/http"

	"github.com/go-gateway/internal/api/handler"
	"github.com/go-gateway/internal/api/middleware"
	"github.com/go-gateway/internal/queue"
	"github.com/go-gateway/internal/store"
	"github.com/go-gateway/pkg/config"
)

func NewRouter(cfg *config.Config, s *store.Store, q *queue.Queue) http.Handler {
	mux := http.NewServeMux()

	submitHandler := &handler.SubmitHandler{Store: s, Queue: q}
	authHandler := &handler.AuthHandler{Secret: cfg.JWTSecret}

	mux.HandleFunc("POST /auth", authHandler.Login)
	mux.HandleFunc("POST /submissions", submitHandler.Submit)
	mux.HandleFunc("GET /submissions/{id}", submitHandler.GetSubmission)

	return middleware.RateLimit(middleware.JWTAuth(cfg.JWTSecret)(mux))
}
