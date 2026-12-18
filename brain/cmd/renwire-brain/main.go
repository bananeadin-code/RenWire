package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bananeadin-code/RenWire/brain/internal/api"
	"github.com/bananeadin-code/RenWire/brain/internal/ingest"
	"github.com/bananeadin-code/RenWire/brain/internal/store"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "renwire-brain:", err)
		os.Exit(1)
	}
}

func run() error {
	ingestAddr := flag.String("ingest-addr", envOr("RENWIRE_INGEST_ADDR", "127.0.0.1:7070"), "address for sensor connections")
	httpAddr := flag.String("http-addr", envOr("RENWIRE_HTTP_ADDR", "127.0.0.1:8080"), "address for the HTTP API")
	capacity := flag.Int("capacity", 10000, "number of recent packets kept in memory")
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	st := store.New(*capacity)

	ln, err := net.Listen("tcp", *ingestAddr)
	if err != nil {
		return fmt.Errorf("listen for sensors: %w", err)
	}

	server := &http.Server{
		Addr:              *httpAddr,
		Handler:           api.New(st),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 2)

	go func() {
		if err := ingest.New(st, logger).Serve(ctx, ln); err != nil {
			errCh <- fmt.Errorf("ingest: %w", err)
		}
	}()

	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("http api: %w", err)
		}
	}()

	logger.Info("renwire-brain started", "ingest_addr", ln.Addr().String(), "http_addr", *httpAddr)

	select {
	case <-ctx.Done():
		logger.Info("shutdown signal received")
	case err := <-errCh:
		return err
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("http shutdown: %w", err)
	}
	logger.Info("renwire-brain stopped")
	return nil
}

func envOr(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
