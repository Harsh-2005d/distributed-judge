package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-gateway/internal/model"

	"github.com/go-gateway/internal/executor"
)

func Execute(w http.ResponseWriter, r *http.Request) {
	var req model.ExecuteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	//get executor of req lang
	exec, err := executor.Get(req.Language)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, model.ExecuteResponse{Error: err.Error()})
		return
	}
	// all executor has run method
	result, runErr := exec.Run(req.Code)

	if runErr == context.DeadlineExceeded {
		writeJSON(w, http.StatusGatewayTimeout, model.ExecuteResponse{Error: "execution timed out"})
		return
	}
	//http resp
	resp := model.ExecuteResponse{
		Output: strings.TrimRight(result.Stdout, "\n"),
	}
	if runErr != nil {
		resp.Error = strings.TrimRight(result.Stderr, "\n")
	}

	writeJSON(w, http.StatusOK, resp)
}

func writeJSON(w http.ResponseWriter, status int, resp model.ExecuteResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(resp)
}
