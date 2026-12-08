package api

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequestLoggingMiddleware(t *testing.T) {
	var logOutput bytes.Buffer

	logger := slog.New(
		slog.NewJSONHandler(&logOutput, nil),
	)

	handlerExecuted := false

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handlerExecuted = true
		w.WriteHeader(http.StatusOK)
	})

	handler := RequestLoggingMiddleware(logger, next)

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/test", nil)

	handler.ServeHTTP(recorder, request)

	// Verify that the downstream handler executed.
	if !handlerExecuted {
		t.Fatal("downstream handler was not executed")
	}

	// Extract request ID from the HTTP response.
	responseID := recorder.Header().Get("X-Request-ID")

	if responseID == "" {
		t.Fatal("X-Request-ID header is missing")
	}

	// Decode the captured JSON log.
	var logEntry map[string]any

	if err := json.Unmarshal(logOutput.Bytes(), &logEntry); err != nil {
		t.Fatalf("failed to decode JSON log: %v", err)
	}

	// Verify that response and log contain the same request ID.
	loggedID, ok := logEntry["request_id"].(string)

	if !ok {
		t.Fatal("request_id missing from log")
	}

	if loggedID != responseID {
		t.Fatalf("request IDs don't match: response=%s log=%s", responseID, loggedID)
	}

	// Verify other log fields.
	if logEntry["method"] != http.MethodGet {
		t.Errorf("unexpected method: %v", logEntry["method"])
	}

	if logEntry["path"] != "/test" {
		t.Errorf("unexpected path: %v", logEntry["path"])
	}
}
