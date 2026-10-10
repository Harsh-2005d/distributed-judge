package store

import (
	"context"
	"time"

	"github.com/go-gateway/internal/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	db *pgxpool.Pool
}

func New(connStr string) (*Store, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, connStr)
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, err
	}

	return &Store{db: pool}, nil
}

func (s *Store) CreateSubmission(ctx context.Context, sub *model.Submission) (*model.Submission, error) {
	err := s.db.QueryRow(ctx, `
		INSERT INTO submissions (user_id, problem_id, language, source_code, cpu_time_limit_ms, memory_limit_kb, test_case_file_key)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, status, queued_at, created_at, updated_at
	`, sub.UserID, sub.ProblemID, sub.Language, sub.SourceCode, sub.CPUTimeLimitMS, sub.MemoryLimitKB, sub.TestCaseFileKey).Scan(
		&sub.ID, &sub.Status, &sub.QueuedAt, &sub.CreatedAt, &sub.UpdatedAt,
	)

	return sub, err
}

func (s *Store) GetSubmission(ctx context.Context, id uuid.UUID) (*model.Submission, error) {
	sub := &model.Submission{}

	err := s.db.QueryRow(ctx, `
		SELECT id, user_id, problem_id, language, source_code, cpu_time_limit_ms, wall_time_limit_ms, memory_limit_kb, stack_limit_kb, max_processes, max_file_size_kb, test_case_file_key, status, verdict, stdout, stderr, compile_output, execution_time_ms, memory_kb, exit_code, exit_signal, queued_at, started_at, finished_at, created_at, updated_at
		FROM submissions WHERE id = $1
	`, id).Scan(
		&sub.ID, &sub.UserID, &sub.ProblemID, &sub.Language, &sub.SourceCode,
		&sub.CPUTimeLimitMS, &sub.WallTimeLimitMS, &sub.MemoryLimitKB, &sub.StackLimitKB,
		&sub.MaxProcesses, &sub.MaxFileSizeKB, &sub.TestCaseFileKey,
		&sub.Status, &sub.Verdict, &sub.Stdout, &sub.Stderr, &sub.CompileOutput,
		&sub.ExecutionTimeMS, &sub.MemoryKB, &sub.ExitCode, &sub.ExitSignal,
		&sub.QueuedAt, &sub.StartedAt, &sub.FinishedAt, &sub.CreatedAt, &sub.UpdatedAt,
	)

	return sub, err
}

func (s *Store) UpdateVerdict(ctx context.Context, id uuid.UUID, status string, verdict *string, stdout *string, stderr *string) error {
	_, err := s.db.Exec(ctx, `
		UPDATE submissions
		SET status = $1, verdict = $2, stdout = $3, stderr = $4, finished_at = NOW(), updated_at = NOW()
		WHERE id = $5
	`, status, verdict, stdout, stderr, id)
	return err
}

func (s *Store) ResetToQueued(ctx context.Context, id uuid.UUID) error {
	_, err := s.db.Exec(ctx, `
		UPDATE submissions
		SET status = 'queued', updated_at = NOW()
		WHERE id = $1
	`, id)
	return err
}

