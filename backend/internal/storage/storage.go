// Package storage encapsula el almacenamiento de documentos en Cloudflare R2 (API S3).
package storage

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

type Storage struct {
	client *s3.Client
	bucket string
}

// New crea el cliente S3 apuntando al endpoint de R2 (https://<account_id>.r2.cloudflarestorage.com).
func New(endpoint, accessKeyID, secretAccessKey, bucket string) (*Storage, error) {
	if !strings.HasPrefix(endpoint, "https://") {
		return nil, errors.New("R2_ENDPOINT debe comenzar con https://")
	}
	client := s3.New(s3.Options{
		BaseEndpoint: aws.String(endpoint),
		Region:       "auto", // única región de R2
		Credentials:  credentials.NewStaticCredentialsProvider(accessKeyID, secretAccessKey, ""),
		UsePathStyle: true,
	})
	return &Storage{client: client, bucket: bucket}, nil
}

// Ping verifica que R2 responda y que el bucket exista.
func (s *Storage) Ping(ctx context.Context) error {
	_, err := s.client.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: &s.bucket})
	var notFound *types.NotFound
	if errors.As(err, &notFound) {
		return fmt.Errorf("el bucket %q no existe", s.bucket)
	}
	return err
}
