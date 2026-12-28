package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHealthcheck(t *testing.T) {
	healthy := httptest.NewServer(newHandler())
	defer healthy.Close()
	if code := healthcheck(healthy.URL + "/healthz"); code != 0 {
		t.Errorf("healthy gateway: got %d", code)
	}
	if code := healthcheck(healthy.URL + "/missing"); code != 1 {
		t.Errorf("wrong answer: got %d", code)
	}
	healthy.Close()
	if code := healthcheck(healthy.URL + "/healthz"); code != 1 {
		t.Errorf("stopped gateway: got %d", code)
	}
}

func TestHealthzAcceptsOnlyGet(t *testing.T) {
	recorder := httptest.NewRecorder()
	newHandler().ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/healthz", http.NoBody))
	if recorder.Code != http.StatusMethodNotAllowed {
		t.Errorf("got %d", recorder.Code)
	}
}

func TestRunStopsWithItsContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- run(ctx) }()
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Error(err)
		}
	case <-time.After(10 * time.Second):
		t.Error("the gateway did not stop")
	}
}
