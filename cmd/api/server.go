package main

import (
	"bimbelin/internal/platform/config"
	"context"

	"errors"
	"log/slog"
	"net"
	"net/http"
	"time"
)

func NewServer(cfg config.Server, h http.Handler) *http.Server {
	return &http.Server{
		Addr:              cfg.Addr(),
		Handler:           h,
		ReadTimeout:       cfg.ReadTimeout,
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
	}
}

func serve(ctx context.Context, sv *http.Server, sdt time.Duration) error {
	listener, err := net.Listen("tcp", sv.Addr)
	if err != nil {
		return err
	}

	_, port, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		listener.Close()
		return err
	}

	errc := make(chan error, 1)

	go func() {
		slog.Info("server dimulai", "port", port)
		errc <- sv.Serve(listener)
	}()

	select {
	case err := <-errc:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		slog.Info("server dimatikan", "alasan", ctx.Err())
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), sdt)
	defer cancel()

	if err := sv.Shutdown(shutdownCtx); err != nil {
		sv.Close()
		return err
	}

	slog.Info("server berhenti")
	return nil
}
