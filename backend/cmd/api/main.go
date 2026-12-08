package main

import (
	"context"
	"errors"
	"github.com/Immortal-002/design-platform/backend/internal/api"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	mux := http.NewServeMux()
	api.RegisterRoutes(mux)

	addr := os.Getenv("APP_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	logger := slog.New(
		slog.NewJSONHandler(os.Stdout, nil),
	)
	slog.SetDefault(logger)
	srv := &http.Server{
		Addr:              addr,
		Handler:           api.RequestLoggingMiddleware(logger, mux),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	sigCh := make(chan os.Signal, 1)

	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigCh)
	log.Println("Design Platform API starting on", addr)

	go func() {
		errCh <- srv.ListenAndServe()
	}()
	select {
	case sig := <-sigCh:
		log.Printf("Received %s. Starting graceful shutdown...", sig)

		ctx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		if err := srv.Shutdown(ctx); err != nil {
			log.Printf("Graceful shutdown failed: %v", err)

			if closeErr := srv.Close(); closeErr != nil {
				log.Printf("Forced shutdown failed: %v", closeErr)
			}
		}
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("HTTP server failed: %v", err)
			return
		}
	}

	log.Println("Design Platform API stopped")
}
