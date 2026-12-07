package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestGracefulShutdownWaitsForInFlightRequest(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		started <- struct{}{}

		select {
		case <-release:
			_, _ = w.Write([]byte("finished"))

		case <-r.Context().Done():
			return
		}
	})
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{
		Handler: handler,
	}
	serveErr := make(chan error, 1)

	go func() {
		serveErr <- srv.Serve(listener)
	}()

	defer srv.Close()
	clientDone := make(chan error, 1)
	go func() {
		resp, err := http.Get("http://" + listener.Addr().String())
		if err != nil {
			clientDone <- err
			return
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			clientDone <- err
			return
		}
		if resp.StatusCode != http.StatusOK {
			clientDone <- fmt.Errorf("unexpected status: %d", resp.StatusCode)
			return
		}

		if string(body) != "finished" {
			clientDone <- fmt.Errorf("unexpected body: %q", body)
			return
		}

		clientDone <- nil
	}()

	<-started

	shutdownDone := make(chan error, 1)

	go func() {
		ctx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()

		shutdownDone <- srv.Shutdown(ctx)
	}()
	select {
	case err := <-serveErr:
		if !errors.Is(err, http.ErrServerClosed) {
			t.Fatalf("unexpected Serve error: %v", err)
		}

	case <-time.After(2 * time.Second):
		t.Fatal("server listener did not close")
	}
	select {
	case err := <-shutdownDone:
		t.Fatalf("shutdown returned before request finished: %v", err)

	case <-time.After(100 * time.Millisecond):
		// Expected: shutdown is still waiting.
	}
	close(release)

	// Verify that the HTTP request completed successfully.
	select {
	case err := <-clientDone:
		if err != nil {
			t.Fatalf("HTTP request failed: %v", err)
		}

	case <-time.After(2 * time.Second):
		t.Fatal("HTTP request did not finish")
	}
	select {
	case err := <-shutdownDone:
		if err != nil {
			t.Fatalf("shutdown failed: %v", err)
		}

	case <-time.After(2 * time.Second):
		t.Fatal("shutdown did not finish")
	}

}
