package storage

import (
	"context"
	
	"github.com/go-gateway/internal/model"
)

type Provider interface {
	GetTestCases(ctx context.Context, key string) ([]model.TestCase, error)
}
