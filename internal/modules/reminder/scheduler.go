package reminder

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

const (
	jamKirim    = 20
	jedaUlang   = 5 * time.Minute
	batasProses = 30 * time.Second
)

var zonaWIB = time.FixedZone("WIB", 7*60*60)

type service interface {
	KirimReminder(ctx context.Context, tanggal time.Time) error
}

type Scheduler struct {
	svc service
}

func NewScheduler(svc service) *Scheduler {
	return &Scheduler{
		svc: svc,
	}
}

func (s *Scheduler) Mulai(ctx context.Context) <-chan struct{} {
	selesai := make(chan struct{})
	go func() {
		defer close(selesai)
		s.jalankan(ctx)
	}()
	return selesai
}

func (s *Scheduler) jalankan(ctx context.Context) {
	for {
		sekarang := time.Now().In(zonaWIB)
		waktuKirim := time.Date(sekarang.Year(), sekarang.Month(), sekarang.Day(), jamKirim, 0, 0, 0, zonaWIB)
		if sekarang.Before(waktuKirim) {
			if !tunggu(ctx, waktuKirim.Sub(sekarang)) {
				return
			}
			continue
		}

		besok := waktuKirim.AddDate(0, 0, 1)
		jeda := besok.Sub(sekarang)
		if err := s.kirim(ctx, besok); err != nil {
			slog.Error("kirim reminder gagal", slog.Any("error", err))
			jeda = jedaUlang
		}
		if !tunggu(ctx, jeda) {
			return
		}
	}
}

func (s *Scheduler) kirim(ctx context.Context, tanggal time.Time) (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("panic: %v", p)
		}
	}()

	ctx, cancel := context.WithTimeout(ctx, batasProses)
	defer cancel()
	return s.svc.KirimReminder(ctx, tanggal)
}

func tunggu(ctx context.Context, lama time.Duration) bool {
	timer := time.NewTimer(lama)
	defer timer.Stop()

	select {
	case <-timer.C:
		return true
	case <-ctx.Done():
		return false
	}
}
