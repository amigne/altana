package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"
)

// fileView is what the file interface learns about a file.
type fileView struct {
	ID    int64  `json:"id"`
	Area  string `json:"area"`
	Name  string `json:"name"`
	Size  int64  `json:"size"`
	State state  `json:"state"`
	// Transferring means that the file is being sent to the user, and does not expire.
	Transferring bool `json:"transferring"`
	// Both are absent if the file is incomplete.
	CompletedAt time.Time `json:"completedAt,omitzero"`
	ExpiresAt   time.Time `json:"expiresAt,omitzero"`
}

type listView struct {
	// Now is the time of the server: the clock of the user's computer may differ.
	Now                 time.Time  `json:"now"`
	DeleteAfterTransfer bool       `json:"deleteAfterTransfer"`
	GraceSeconds        float64    `json:"graceSeconds"`
	Files               []fileView `json:"files"`
	Notices             []notice   `json:"notices"`
}

func (f *files) serveList(w http.ResponseWriter, r *http.Request) {
	view, err := f.view(r.Context())
	if err != nil {
		serveError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(view); err != nil {
		slog.Debug("The list was not received", "error", err)
	}
}

func (f *files) view(ctx context.Context) (listView, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	records, err := f.store.list(ctx, "")
	if err != nil {
		return listView{}, err
	}
	view := listView{
		Now: f.now().UTC(), DeleteAfterTransfer: f.deleteAfterTransfer, GraceSeconds: f.grace.Seconds(),
		Files: make([]fileView, 0, len(records)), Notices: append([]notice{}, f.currentNotices()...),
	}
	for _, r := range records {
		file := fileView{ID: r.id, Area: r.area, Name: r.path, Size: r.size, State: r.state, Transferring: f.active[r.id] > 0}
		if r.state != incomplete {
			file.CompletedAt, file.ExpiresAt = r.completedAt.UTC(), r.expiresAt.UTC()
		}
		view.Files = append(view.Files, file)
	}
	return view, nil
}

func serveError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, errNotFound):
		http.NotFound(w, r)
		return
	case errors.Is(err, errChanged):
		http.Error(w, "The file has just changed", http.StatusConflict)
		return
	}
	if r.Context().Err() == nil {
		slog.Error("A request failed", "route", r.Pattern, "error", err)
	}
	http.Error(w, "Internal error", http.StatusInternalServerError)
}

// rememberUser records who uses the remote browser when the display opens.
func (f *files) rememberUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isWebSocket(r) {
			if err := f.store.setBrowserUser(r.Context(), userOf(r)); err != nil {
				serveError(w, r, err)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
