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
	SubmissionID    string  `json:"submission_id"`
	Language        string  `json:"language"`
	Code            string  `json:"code"`
	TimeLimit       float64 `json:"time_limit"`
	MemoryLimit     int     `json:"memory_limit"`
	TestCaseFileKey string  `json:"test_case_file_key"`
	RawPayload      string  `json:"-"`
}

type Submission struct {
	ID uuid.UUID `json:"id"`

	UserID    uuid.UUID  `json:"user_id"`
	ProblemID *uuid.UUID `json:"problem_id"`

	Language   string `json:"language"`
	SourceCode string `json:"source_code"`

	// Execution limits
	CPUTimeLimitMS  int  `json:"cpu_time_limit_ms"`
	WallTimeLimitMS *int `json:"wall_time_limit_ms"`

	MemoryLimitKB int  `json:"memory_limit_kb"`
	StackLimitKB  *int `json:"stack_limit_kb"`

	MaxProcesses  *int `json:"max_processes"`
	MaxFileSizeKB *int `json:"max_file_size_kb"`

	// Immutable test-case snapshot
	TestCaseFileKey string `json:"test_case_file_key"`

	// State
	Status  string  `json:"status"`
	Verdict *string `json:"verdict"`

	// Results
	Stdout        *string `json:"stdout"`
	Stderr        *string `json:"stderr"`
	CompileOutput *string `json:"compile_output"`

	ExecutionTimeMS *int `json:"execution_time_ms"`
	MemoryKB        *int `json:"memory_kb"`

	ExitCode   *int `json:"exit_code"`
	ExitSignal *int `json:"exit_signal"`

	// Lifecycle
	QueuedAt   time.Time  `json:"queued_at"`
	StartedAt  *time.Time `json:"started_at"`
	FinishedAt *time.Time `json:"finished_at"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Result struct {
	Stdout        string
	Stderr        string
	ExitCode      int
	IsolateStatus string
	Verdict       string // aggregated verdict, e.g. Accepted, Wrong Answer
	TestCases     []TestCaseResult
}

type TestCase struct {
	ID             int
	Input          string
	ExpectedOutput string
}

type TestCaseResult struct {
	ID            int
	Verdict       string
	Time          float64
	Memory        int
	Stdout        string
	Stderr        string
	ExitCode      int
	IsolateStatus string
}
