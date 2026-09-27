package s3

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/go-gateway/internal/model"
)

type Provider struct {
	client *s3.Client
	bucket string
}

func New(ctx context.Context, bucket string, region string) (*Provider, error) {
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(region))
	if err != nil {
		return nil, fmt.Errorf("unable to load SDK config: %w", err)
	}

	client := s3.NewFromConfig(cfg)
	return &Provider{
		client: client,
		bucket: bucket,
	}, nil
}

func (p *Provider) GetTestCases(ctx context.Context, key string) ([]model.TestCase, error) {
	cacheDir := filepath.Join("/tmp/testcases", key)

	// Check if already cached
	if _, err := os.Stat(cacheDir); os.IsNotExist(err) {
		if err := os.MkdirAll(cacheDir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create cache dir: %w", err)
		}

		paginator := s3.NewListObjectsV2Paginator(p.client, &s3.ListObjectsV2Input{
			Bucket: aws.String(p.bucket),
			Prefix: aws.String(key),
		})

		for paginator.HasMorePages() {
			page, err := paginator.NextPage(ctx)
			if err != nil {
				return nil, fmt.Errorf("failed to list s3 objects: %w", err)
			}
			for _, obj := range page.Contents {
				objKey := aws.ToString(obj.Key)
				if !strings.HasSuffix(objKey, ".in") && !strings.HasSuffix(objKey, ".out") {
					continue
				}

				resp, err := p.client.GetObject(ctx, &s3.GetObjectInput{
					Bucket: aws.String(p.bucket),
					Key:    obj.Key,
				})
				if err != nil {
					return nil, fmt.Errorf("failed to download s3 object %s: %w", objKey, err)
				}
				defer resp.Body.Close()

				// objKey might look like "problem_123/1.in"
				baseName := filepath.Base(objKey)
				localPath := filepath.Join(cacheDir, baseName)

				out, err := os.Create(localPath)
				if err != nil {
					return nil, fmt.Errorf("failed to create local file %s: %w", localPath, err)
				}

				if _, err := io.Copy(out, resp.Body); err != nil {
					out.Close()
					return nil, fmt.Errorf("failed to save s3 object %s: %w", objKey, err)
				}
				out.Close()
			}
		}
	}

	// Read from cache directory just like LocalProvider
	var testCases []model.TestCase
	files, err := os.ReadDir(cacheDir)
	if err != nil {
		return nil, err
	}

	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".in") {
			baseName := strings.TrimSuffix(file.Name(), ".in")
			inPath := filepath.Join(cacheDir, file.Name())
			outPath := filepath.Join(cacheDir, baseName+".out")

			inData, err := os.ReadFile(inPath)
			if err != nil {
				continue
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
