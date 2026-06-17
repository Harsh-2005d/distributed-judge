package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-gateway/internal/model"
	"github.com/go-gateway/internal/queue"
	"github.com/go-gateway/internal/store"
	"github.com/google/uuid"
)

type SubmitHandler struct {
	Store *store.Store
	Queue *queue.Queue
}

type submitRequest struct {
	Language string `json:"language"`
	Code     string `json:"code"`
}

func (h *SubmitHandler) Submit(w http.ResponseWriter, r *http.Request) {
	var req submitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.Language == "" || req.Code == "" {
		http.Error(w, "language and code are required", http.StatusBadRequest)
		return
	}

	// 1. Write to Postgres
	sub, err := h.Store.CreateSubmission(r.Context(), req.Language, req.Code)
	if err != nil {
		http.Error(w, "failed to create submission", http.StatusInternalServerError)
		return
	}

	// 2. Push to Redis
	if err := h.Queue.Push(r.Context(), model.Job{
		SubmissionID: sub.ID.String(),
		Language:     sub.Language,
		Code:         sub.Code,
	}); err != nil {
		http.Error(w, "failed to queue submission", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(sub)
}

func (h *SubmitHandler) GetSubmission(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "invalid submission id", http.StatusBadRequest)
		return
	}

	sub, err := h.Store.GetSubmission(r.Context(), id)
	if err != nil {
		http.Error(w, "submission not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sub)
}
