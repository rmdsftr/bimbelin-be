package storage

import (
	"context"
	"fmt"
	"io"
	"slices"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"

	"bimbelin/internal/platform/config"
)

const maksHapusSekaligus = 1000

type R2 struct {
	client  *s3.Client
	presign *s3.PresignClient
	bucket  string
}

func NewR2(cfg config.Cloudflare) *R2 {
	client := s3.New(s3.Options{
		Region:                     "auto",
		BaseEndpoint:               aws.String(fmt.Sprintf("https://%s.r2.cloudflarestorage.com", cfg.AccountID)),
		Credentials:                aws.NewCredentialsCache(credentials.NewStaticCredentialsProvider(cfg.AccessKeyID, cfg.SecretAccessKey, "")),
		UsePathStyle:               true,
		RequestChecksumCalculation: aws.RequestChecksumCalculationWhenRequired,
		ResponseChecksumValidation: aws.ResponseChecksumValidationWhenRequired,
	})
	return &R2{
		client:  client,
		presign: s3.NewPresignClient(client),
		bucket:  cfg.Bucket,
	}
}

func (r *R2) Upload(ctx context.Context, key string, body io.Reader, size int64, contentType string) error {
	_, err := r.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(r.bucket),
		Key:           aws.String(key),
		Body:          body,
		ContentLength: aws.Int64(size),
		ContentType:   aws.String(contentType),
	})
	if err != nil {
		return fmt.Errorf("upload %s ke r2: %w", key, err)
	}
	return nil
}

func (r *R2) Hapus(ctx context.Context, key string) error {
	_, err := r.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(r.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("hapus %s dari r2: %w", key, err)
	}
	return nil
}

func (r *R2) HapusBanyak(ctx context.Context, keys []string) error {
	for potongan := range slices.Chunk(keys, maksHapusSekaligus) {
		objek := make([]types.ObjectIdentifier, len(potongan))
		for i, key := range potongan {
			objek[i] = types.ObjectIdentifier{Key: aws.String(key)}
		}
		out, err := r.client.DeleteObjects(ctx, &s3.DeleteObjectsInput{
			Bucket: aws.String(r.bucket),
			Delete: &types.Delete{Objects: objek, Quiet: aws.Bool(true)},
		})
		if err != nil {
			return fmt.Errorf("hapus %d file dari r2: %w", len(potongan), err)
		}
		if len(out.Errors) > 0 {
			gagal := out.Errors[0]
			return fmt.Errorf("hapus %d dari %d file dari r2 gagal, pertama %s: %s %s", len(out.Errors), len(potongan), aws.ToString(gagal.Key), aws.ToString(gagal.Code), aws.ToString(gagal.Message))
		}
	}
	return nil
}

func (r *R2) URLSementara(ctx context.Context, key string, ttl time.Duration) (string, error) {
	req, err := r.presign.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(r.bucket),
		Key:    aws.String(key),
	}, s3.WithPresignExpires(ttl))
	if err != nil {
		return "", fmt.Errorf("buat url sementara %s dari r2: %w", key, err)
	}
	return req.URL, nil
}
