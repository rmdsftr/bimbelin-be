package photo

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"io"

	"github.com/gen2brain/h265/heic"
)

const (
	MaxHEICMegapixels = 25

	maxHEICPixels = MaxHEICMegapixels * 1_000_000
	jpegQuality   = 90
)

var (
	ErrHEICUnreadable = errors.New("heic tidak bisa dibaca")
	ErrHEICTooLarge   = errors.New("resolusi heic terlalu besar")
)

var converting = make(chan struct{}, 1)

func HEICToJPEG(ctx context.Context, f io.ReadSeeker) (result []byte, err error) {
	select {
	case converting <- struct{}{}:
		defer func() { <-converting }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	defer func() {
		if p := recover(); p != nil {
			result, err = nil, fmt.Errorf("%w: panic: %v", ErrHEICUnreadable, p)
		}
	}()

	cfg, err := heic.DecodeConfig(f)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrHEICUnreadable, err)
	}
	if cfg.Width*cfg.Height > maxHEICPixels {
		return nil, fmt.Errorf("%w: %dx%d", ErrHEICTooLarge, cfg.Width, cfg.Height)
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}

	img, err := heic.Decode(f, heic.Options{AutoRotate: true, FrameSizeLimit: maxHEICPixels, Threads: 1})
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrHEICUnreadable, err)
	}
	if n, ok := img.(*image.NRGBA); ok {
		img = &image.RGBA{Pix: n.Pix, Stride: n.Stride, Rect: n.Rect}
	}

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: jpegQuality}); err != nil {
		return nil, fmt.Errorf("ubah heic ke jpg: %w", err)
	}
	return buf.Bytes(), nil
}
