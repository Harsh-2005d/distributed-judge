package api

import (
	"net/http"

	"github.com/go-gateway/internal/api/handler"
	"github.com/go-gateway/internal/queue"
	"github.com/go-gateway/internal/store"
)

func NewRouter(s *store.Store, q *queue.Queue) *http.ServeMux {
	mux := http.NewServeMux()

	submitHandler := &handler.SubmitHandler{Store: s, Queue: q}

	mux.HandleFunc("POST /submissions", submitHandler.Submit)
	mux.HandleFunc("GET /submissions/{id}", submitHandler.GetSubmission)
	mux.HandleFunc("POST /execute", handler.Execute) // kept from before

	return mux
}
