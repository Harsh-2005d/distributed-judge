package handler

import (
	"encoding/json"
	"fmt"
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
	UserID          string  `json:"user_id"`
	ProblemID       *string `json:"problem_id"`
	Language        string  `json:"language"`
	Code            string  `json:"code"`
	TimeLimitMS     int     `json:"time_limit_ms"`
	MemoryLimitKB   int     `json:"memory_limit_kb"`
	TestCaseFileKey string  `json:"test_case_file_key"`
}

func (h *SubmitHandler) Submit(w http.ResponseWriter, r *http.Request) {
	var req submitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.Language == "" || req.Code == "" || req.UserID == "" || req.TestCaseFileKey == "" {
		http.Error(w, "user_id, language, code, and test_case_file_key are required", http.StatusBadRequest)
		return
	}

	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		http.Error(w, "invalid user_id format", http.StatusBadRequest)
		return
	}

	var problemID *uuid.UUID
	if req.ProblemID != nil {
		pid, err := uuid.Parse(*req.ProblemID)
		if err != nil {
			http.Error(w, "invalid problem_id format", http.StatusBadRequest)
			return
		}
		problemID = &pid
	}

	if req.TimeLimitMS <= 0 || req.MemoryLimitKB <= 0 {
		http.Error(w, "time_limit_ms and memory_limit_kb are required and must be positive", http.StatusBadRequest)
		return
	}

	sub := &model.Submission{
		UserID:          userID,
		ProblemID:       problemID,
		Language:        req.Language,
		SourceCode:      req.Code,
		CPUTimeLimitMS:  req.TimeLimitMS,
		MemoryLimitKB:   req.MemoryLimitKB,
		TestCaseFileKey: req.TestCaseFileKey,
	}

	sub, err = h.Store.CreateSubmission(r.Context(), sub)
	if err != nil {
		fmt.Println(err)
		http.Error(w, "failed to create submission", http.StatusInternalServerError)
		return
	}

	// 2. Push to Redis
	if err := h.Queue.Push(r.Context(), model.Job{
		SubmissionID:    sub.ID.String(),
		Language:        sub.Language,
		Code:            sub.SourceCode,
		TimeLimit:       float64(req.TimeLimitMS) / 1000.0, // Convert ms back to seconds if Job requires it
		MemoryLimit:     req.MemoryLimitKB,
		TestCaseFileKey: req.TestCaseFileKey,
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
