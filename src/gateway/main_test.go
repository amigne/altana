package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHealthcheck(t *testing.T) {
	healthy := httptest.NewServer(newHandler(testConfig(t), nil))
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
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/healthz", http.NoBody)
	request.Host = testHost
	newHandler(testConfig(t), nil).ServeHTTP(recorder, request)
	// Other methods go to the protected part.
	if recorder.Code != http.StatusUnauthorized {
		t.Errorf("got %d", recorder.Code)
	}
}

func TestRunStopsWithItsContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- run(ctx, testConfig(t)) }()
	for healthcheck("http://localhost"+address+"/healthz") != 0 {
		select {
		case err := <-done:
			t.Fatal(err)
		case <-time.After(10 * time.Millisecond):
		}
	}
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
