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

func (s *Store) CreateSubmission(ctx context.Context, language, code string) (*model.Submission, error) {
	sub := &model.Submission{}

	err := s.db.QueryRow(ctx, `
		INSERT INTO submissions (language, code)
		VALUES ($1, $2)
		RETURNING id, language, code, status, output, error, created_at, finished_at
	`, language, code).Scan(
		&sub.ID, &sub.Language, &sub.Code,
		&sub.Status, &sub.Output, &sub.Error,
		&sub.CreatedAt, &sub.FinishedAt,
	)

	return sub, err
}

func (s *Store) GetSubmission(ctx context.Context, id uuid.UUID) (*model.Submission, error) {
	sub := &model.Submission{}

	err := s.db.QueryRow(ctx, `
		SELECT id, language, code, status, output, error, created_at, finished_at
		FROM submissions WHERE id = $1
	`, id).Scan(
		&sub.ID, &sub.Language, &sub.Code,
		&sub.Status, &sub.Output, &sub.Error,
		&sub.CreatedAt, &sub.FinishedAt,
	)

	return sub, err
}

func (s *Store) UpdateVerdict(ctx context.Context, id uuid.UUID, status, output, errMsg string) error {
	_, err := s.db.Exec(ctx, `
		UPDATE submissions
		SET status = $1, output = $2, error = $3, finished_at = NOW()
		WHERE id = $4
	`, status, output, errMsg, id)
	return err
}
