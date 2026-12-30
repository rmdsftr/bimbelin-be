package honor

import (
	"context"
	"io"
	"time"
)

type PenyimpananFoto interface {
	Upload(ctx context.Context, key string, body io.Reader, size int64, contentType string) error
	Hapus(ctx context.Context, key string) error
	URLSementara(ctx context.Context, key string, ttl time.Duration) (string, error)
}
