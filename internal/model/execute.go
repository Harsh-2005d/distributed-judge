package model

import (
	"time"

	"github.com/google/uuid"
)

type ExecuteRequest struct {
	Language string `json:"language"`
	Code     string `json:"code"`
}

type ExecuteResponse struct {
	Output string `json:"output"`
	Error  string `json:"error,omitempty"`
}

type Job struct {
	SubmissionID string  `json:"submission_id"`
	Language     string  `json:"language"`
	Code         string  `json:"code"`
	TimeLimit    float64 `json:"time_limit"`
	MemoryLimit  int     `json:"memory_limit"`
}

type Submission struct {
	ID         uuid.UUID  `json:"id"`
	Language   string     `json:"language"`
	Code       string     `json:"code"`
	Status     string     `json:"status"`
	Output     *string    `json:"output"`
	Error      *string    `json:"error"`
	CreatedAt  time.Time  `json:"created_at"`
	FinishedAt *time.Time `json:"finished_at"`
}

type Result struct {
	Stdout   string
	Stderr   string
	ExitCode int
}
