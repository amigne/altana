package main

import (
	"net/http"
	"strings"
	"testing"
)

func TestTheInterfaceIsServed(t *testing.T) {
	s := newStack(t)
	for path, content := range map[string]string{
		"/": `src="/assets/app.js"`, "/assets/app.js": "refresh", "/assets/style.css": "color", "/assets/icon.svg": "<svg",
	} {
		if status, _ := s.send(t, http.MethodGet, path, nil); status != http.StatusUnauthorized {
			t.Errorf("without a session, %s answered %d", path, status)
		}
		status, body := s.send(t, http.MethodGet, path, map[string]string{"Cookie": validCookie})
		if status != http.StatusOK || !strings.Contains(body, content) {
			t.Errorf("%s answered %d %q", path, status, body)
		}
	}
	for _, path := range []string{"/assets/", "/assets/missing", "/assets/..%2fweb.go", "/assets/%2e%2e", "/index.html"} {
		status, body := s.send(t, http.MethodGet, path, map[string]string{"Cookie": validCookie})
		if status == http.StatusOK || strings.Contains(body, "package main") {
			t.Errorf("%s answered %d", path, status)
		}
	}
}
