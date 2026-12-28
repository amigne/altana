package main

import (
	"encoding/json"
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
	// Both are absent if the file is incomplete.
	CompletedAt time.Time `json:"completedAt,omitzero"`
	ExpiresAt   time.Time `json:"expiresAt,omitzero"`
}

type listView struct {
	// Now is the time of the server: the clock of the user's computer may differ.
	Now   time.Time  `json:"now"`
	Files []fileView `json:"files"`
}

func (f *files) serveList(w http.ResponseWriter, r *http.Request) {
	records, err := f.store.list(r.Context(), "")
	if err != nil {
		serveError(w, r, err)
		return
	}
	view := listView{Now: f.now().UTC(), Files: make([]fileView, 0, len(records))}
	for _, r := range records {
		file := fileView{ID: r.id, Area: r.area, Name: r.path, Size: r.size, State: r.state}
		if r.state != incomplete {
			file.CompletedAt, file.ExpiresAt = r.completedAt.UTC(), r.expiresAt.UTC()
		}
		view.Files = append(view.Files, file)
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(view); err != nil {
		slog.Debug("The list was not received", "error", err)
	}
}

func serveError(w http.ResponseWriter, r *http.Request, err error) {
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
