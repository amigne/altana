// The gateway is the only way in to the remote browser.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

const address = ":8080"

func main() {
	if len(os.Args) == 2 && os.Args[1] == "healthcheck" {
		os.Exit(healthcheck("http://localhost" + address + "/healthz"))
	}
	settings, err := readConfig()
	if err != nil {
		slog.Error("The settings are not valid", "error", err)
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err = run(ctx, settings)
	stop()
	if err != nil {
		slog.Error("The gateway stopped", "error", err)
		os.Exit(1)
	}
}

// run serves requests until ctx is cancelled.
func run(ctx context.Context, settings config) (err error) {
	files, err := openFiles(ctx, settings)
	if err != nil {
		return err
	}
	watching, stopWatching := context.WithCancel(ctx)
	var watched sync.WaitGroup
	watched.Go(func() { files.watch(watching, settings.cleanupInterval) })
	defer func() {
		stopWatching()
		watched.Wait()
		err = errors.Join(err, files.close())
	}()
	server := &http.Server{
		Addr:              address,
		Handler:           newHandler(settings, files),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	failed := make(chan error, 1)
	go func() { failed <- server.ListenAndServe() }()
	slog.Info("The gateway is ready", "address", address)
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	// The parent context is cancelled, but the last requests may still end.
	stopping, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	err = server.Shutdown(stopping)
	if errors.Is(err, context.DeadlineExceeded) {
		return server.Close()
	}
	return err
}

func newHandler(settings config, files *files) http.Handler {
	protected := http.NewServeMux()
	protected.Handle(browserPath, files.rememberUser(files.limitUploads(newBrowser(settings))))
	protected.HandleFunc("GET /api/files", files.serveList)
	protected.HandleFunc("GET /api/files/{id}/content", files.serveContent)
	protected.HandleFunc("DELETE /api/files/{id}", files.serveDeletion)
	protected.HandleFunc("DELETE /api/notices/{id}", files.serveDismissal)
	protected.HandleFunc("GET /{$}", serveWeb)
	protected.HandleFunc("GET /assets/{name}", serveWeb)

	mux := http.NewServeMux()
	// Traefik protects this path like the others. It is open to the health check of the container only.
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	mux.Handle("/", newLogin(settings).protect(protected))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := w.Header()
		header.Set("X-Content-Type-Options", "nosniff")
		header.Set("X-Frame-Options", "DENY")
		header.Set("Referrer-Policy", "same-origin")
		mux.ServeHTTP(w, r)
	})
}

// healthcheck lets the container check itself: its image has no other program.
func healthcheck(url string) int {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return 1
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return 1
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusNoContent {
		return 1
	}
	return 0
}
