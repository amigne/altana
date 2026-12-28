package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

// sessionCookie is the cookie of Authelia.
const sessionCookie = "authelia_session"

// errNoSession means that the visitor is not logged in with both factors.
var errNoSession = errors.New("no session")

// login asks Authelia who sends a request. Traefik already did, but another container on its network could reach the
// gateway directly and forge the headers that Traefik adds. The gateway therefore ignores them (AU-6).
type login struct {
	host     string
	endpoint string
	client   *http.Client
	interval time.Duration
}

func newLogin(c config) *login {
	return &login{
		host:     c.host,
		endpoint: c.login.JoinPath("/auth/api/authz/forward-auth").String(),
		interval: c.sessionCheckInterval,
		client: &http.Client{
			// Settings of the environment, such as a proxy, do not apply.
			Transport: &http.Transport{MaxIdleConnsPerHost: 16, IdleConnTimeout: time.Minute},
			Timeout:   5 * time.Second,
			// A redirection means that a login is needed.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

// user returns the name of the user that a session cookie belongs to. It also counts as activity in this session.
func (l *login) user(ctx context.Context, cookie string) (string, error) {
	if cookie == "" {
		return "", errNoSession
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, l.endpoint, http.NoBody)
	if err != nil {
		return "", err
	}
	request.Header.Set("X-Forwarded-Method", http.MethodGet)
	request.Header.Set("X-Forwarded-Proto", "https")
	request.Header.Set("X-Forwarded-Host", l.host)
	request.Header.Set("X-Forwarded-Uri", "/")
	request.AddCookie(&http.Cookie{Name: sessionCookie, Value: cookie}) //nolint:gosec // Not a cookie for a browser.
	response, err := l.client.Do(request)
	if err != nil {
		return "", err
	}
	_ = response.Body.Close()
	name := response.Header.Get("Remote-User")
	switch {
	case response.StatusCode == http.StatusOK && name != "":
		return name, nil
	case response.StatusCode >= http.StatusInternalServerError:
		return "", fmt.Errorf("Authelia answered %s", response.Status) //nolint:staticcheck // Authelia is a name.
	default:
		return "", errNoSession
	}
}

type userKey struct{}

// userOf returns the name of the user who sent a request that passed protect.
func userOf(r *http.Request) string {
	name, _ := r.Context().Value(userKey{}).(string)
	return name
}

// protect lets only the requests of a logged-in user through, from pages of this host.
func (l *login) protect(next http.Handler) http.Handler {
	// Other applications under the same domain are "same-site": the SameSite attribute of the cookie does not stop them.
	next = http.NewCrossOriginProtection().Handler(next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != l.host {
			http.Error(w, "Unknown host", http.StatusMisdirectedRequest)
			return
		}
		cookie := sessionOf(r)
		name, err := l.user(r.Context(), cookie)
		if errors.Is(err, errNoSession) {
			http.Error(w, "Login required", http.StatusUnauthorized)
			return
		}
		if err != nil {
			slog.Error("The session could not be checked", "error", err)
			http.Error(w, "The login service does not answer", http.StatusServiceUnavailable)
			return
		}
		ctx := context.WithValue(r.Context(), userKey{}, name)
		if isWebSocket(r) {
			// Browsers do not apply the same-origin policy to WebSockets, but they say which page opens them.
			if r.Header.Get("Origin") != "https://"+l.host {
				http.Error(w, "Wrong origin", http.StatusForbidden)
				return
			}
			// Traefik and the check above only see the opening of a WebSocket (AU-5).
			var cancel context.CancelFunc
			ctx, cancel = context.WithCancel(ctx)
			defer cancel()
			go l.watch(ctx, cancel, cookie, name)
		}
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// watch calls end when the session is over, or when this cannot be checked twice in a row.
func (l *login) watch(ctx context.Context, end context.CancelFunc, cookie, name string) {
	ticker := time.NewTicker(l.interval)
	defer ticker.Stop()
	failed := false
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		current, err := l.user(ctx, cookie)
		if err == nil && current == name {
			failed = false
			continue
		}
		if err == nil || errors.Is(err, errNoSession) || failed {
			slog.Info("A session ended: its WebSocket is closed")
			end()
			return
		}
		failed = true
	}
}

func sessionOf(r *http.Request) string {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return ""
	}
	return cookie.Value
}

func isWebSocket(r *http.Request) bool {
	return strings.EqualFold(r.Header.Get("Upgrade"), "websocket")
}
