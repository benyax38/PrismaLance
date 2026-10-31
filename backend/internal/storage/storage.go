// Package storage encapsula el almacenamiento de documentos en MinIO (API S3).
package storage

import (
	"context"
	"fmt"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type Storage struct {
	client *minio.Client
	bucket string
}

func New(endpoint, accessKey, secretKey, bucket string, useSSL bool) (*Storage, error) {
	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("crear cliente MinIO: %w", err)
	}
	return &Storage{client: client, bucket: bucket}, nil
}

// EnsureBucket crea el bucket si no existe, con Object Lock (que además activa el versionado).
// Object Lock solo se puede activar al crear el bucket.
func (s *Storage) EnsureBucket(ctx context.Context) error {
	exists, err := s.client.BucketExists(ctx, s.bucket)
	if err != nil {
		return fmt.Errorf("consultar bucket %q: %w", s.bucket, err)
	}
	if exists {
		return nil
	}
	if err := s.client.MakeBucket(ctx, s.bucket, minio.MakeBucketOptions{ObjectLocking: true}); err != nil {
		return fmt.Errorf("crear bucket %q: %w", s.bucket, err)
	}
	return nil
}

// Ping verifica que MinIO responda y que el bucket exista.
func (s *Storage) Ping(ctx context.Context) error {
	exists, err := s.client.BucketExists(ctx, s.bucket)
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("el bucket %q no existe", s.bucket)
	}
	return nil
}
