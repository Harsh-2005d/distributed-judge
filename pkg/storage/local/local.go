package local

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/go-gateway/internal/model"
)

type Provider struct{}

func New() *Provider {
	return &Provider{}
}

func (p *Provider) GetTestCases(ctx context.Context, dir string) ([]model.TestCase, error) {
	var testCases []model.TestCase

	files, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".in") {
			baseName := strings.TrimSuffix(file.Name(), ".in")
			inPath := filepath.Join(dir, file.Name())
			outPath := filepath.Join(dir, baseName+".out")

			inData, err := os.ReadFile(inPath)
			if err != nil {
				continue // skip incomplete pairs
			}

			outData, err := os.ReadFile(outPath)
			if err != nil {
				continue
			}

			id := len(testCases) + 1
			if parsedID, err := strconv.Atoi(baseName); err == nil {
				id = parsedID
			}

			testCases = append(testCases, model.TestCase{
				ID:             id,
				Input:          string(inData),
				ExpectedOutput: string(outData),
			})
		}
	}

	return testCases, nil
}
