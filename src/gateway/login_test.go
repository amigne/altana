package main

import (
	"bufio"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const testHost = "altana.example.test"

func testConfig(t *testing.T) config {
	t.Helper()
	nowhere, err := url.Parse("http://127.0.0.1:1")
	if err != nil {
		t.Fatal(err)
	}
	return config{
		host: testHost, login: nowhere, browser: nowhere, sessionCheckInterval: 20 * time.Millisecond,
		database: filepath.Join(t.TempDir(), "altana.db"), downloadDirectory: t.TempDir(), uploadDirectory: t.TempDir(),
		downloadRetention: testRetention, uploadRetention: testRetention, incompleteRetention: testIncompleteRetention,
		cleanupInterval: time.Minute, transferGrace: testGrace, deleteAfterTransfer: true, stallTimeout: 300 * time.Millisecond,
		downloadMaxFile: 1 << 30, downloadMaxTotal: 2 << 30, uploadMaxFile: 1 << 30, uploadMaxTotal: 2 << 30, minFreeSpace: 1,
	}
}

// stack is a gateway between a visitor and imitations of Authelia and Selkies.
type stack struct {
	gateway *httptest.Server
	library *library
	// session is the value of the only valid cookie. loginStatus, if set, is the answer of Authelia to everything.
	session     atomic.Value
	loginStatus atomic.Int32
	// received is the last request that reached Selkies.
	received atomic.Pointer[http.Request]
}

func newStack(t *testing.T) *stack {
	t.Helper()
	s := &stack{}
	s.session.Store(validSession)
	authelia := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if status := int(s.loginStatus.Load()); status != 0 {
			w.WriteHeader(status)
			return
		}
		cookie, err := r.Cookie(sessionCookie)
		if err != nil || cookie.Value != s.session.Load() || r.Header.Get("X-Forwarded-Host") != testHost {
			w.Header().Set("Location", "https://"+testHost+"/auth/")
			w.WriteHeader(http.StatusFound)
			return
		}
		w.Header().Set("Remote-User", "tester")
	}))
	t.Cleanup(authelia.Close)
	selkies := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.received.Store(r.Clone(t.Context()))
		w.Header().Set("Set-Cookie", sessionCookie+"=stolen")
		if !isWebSocket(r) {
			_, _ = io.WriteString(w, "remote browser")
			return
		}
		connection, buffer, err := http.NewResponseController(w).Hijack()
		if err != nil {
			t.Error(err)
			return
		}
		defer func() { _ = connection.Close() }()
		_, _ = buffer.WriteString("HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\n\r\n")
		_ = buffer.Flush()
		_, _ = io.Copy(connection, buffer)
	}))
	t.Cleanup(selkies.Close)

	settings := testConfig(t)
	settings.login, _ = url.Parse(authelia.URL)
	settings.browser, _ = url.Parse(selkies.URL)
	s.library = openLibrary(t, settings)
	t.Cleanup(func() { _ = s.library.close() })
	s.gateway = httptest.NewServer(newHandler(settings, s.library.files))
	t.Cleanup(s.gateway.Close)
	return s
}

func (s *stack) request(t *testing.T, method, path string, headers map[string]string) *http.Request {
	t.Helper()
	request, err := http.NewRequestWithContext(t.Context(), method, s.gateway.URL+path, http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	request.Host = testHost
	for name, value := range headers {
		if name == "Host" {
			request.Host = value
			continue
		}
		request.Header.Set(name, value)
	}
	return request
}

// send returns the status and the body of the answer.
func (s *stack) send(t *testing.T, method, path string, headers map[string]string) (int, string) {
	t.Helper()
	return s.answer(t, s.request(t, method, path, headers))
}

func (s *stack) answer(t *testing.T, request *http.Request) (int, string) {
	t.Helper()
	response, err := http.DefaultTransport.RoundTrip(request)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.Header.Get("Set-Cookie") != "" {
		t.Error("the remote browser set a cookie")
	}
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response.StatusCode, string(body)
}

// Authelia uses such characters in its cookies.
const (
	validSession = "aZ0^$*!#%2B-_"
	validCookie  = sessionCookie + "=" + validSession
)

func TestOnlyALoggedInUserIsServed(t *testing.T) {
	s := newStack(t)
	forged := map[string]string{
		"Remote-User": "tester", "Remote-Groups": "admins", "X-Forwarded-For": "127.0.0.1", "X-Forwarded-Host": testHost,
	}
	for name, headers := range map[string]map[string]string{
		"no cookie":      nil,
		"forged headers": forged,
		"another cookie": {"Cookie": sessionCookie + "=other"},
		"empty cookie":   {"Cookie": sessionCookie + "="},
	} {
		for _, path := range []string{"/", browserPath, "/browser/api/websockets", "/missing"} {
			if status, _ := s.send(t, http.MethodGet, path, headers); status != http.StatusUnauthorized {
				t.Errorf("%s: %s answered %d", name, path, status)
			}
		}
	}
	if s.received.Load() != nil {
		t.Error("a refused request reached the remote browser")
	}
	status, body := s.send(t, http.MethodGet, browserPath, map[string]string{"Cookie": validCookie})
	if status != http.StatusOK || body != "remote browser" {
		t.Errorf("a valid session got %d %q", status, body)
	}
}

func TestTheRequestIsRefusedIfTheLoginServiceFails(t *testing.T) {
	s := newStack(t)
	s.loginStatus.Store(http.StatusInternalServerError)
	status, _ := s.send(t, http.MethodGet, browserPath, map[string]string{"Cookie": validCookie})
	if status != http.StatusServiceUnavailable || s.received.Load() != nil {
		t.Errorf("got %d", status)
	}
	// An answer without a user name is not a login.
	s.loginStatus.Store(http.StatusOK)
	if status, _ := s.send(t, http.MethodGet, browserPath, map[string]string{"Cookie": validCookie}); status != http.StatusUnauthorized {
		t.Errorf("got %d", status)
	}
}

func TestTheRemoteBrowserLearnsNothingAboutTheSession(t *testing.T) {
	s := newStack(t)
	s.send(t, http.MethodGet, "/browser/page?a=b", map[string]string{
		"Cookie": "a=b; " + validCookie, "Authorization": "Basic x", "Remote-User": "tester", "Remote-Email": "x",
		"X-Forwarded-For": "192.0.2.1",
	})
	received := s.received.Load()
	for _, name := range []string{"Cookie", "Authorization", "Remote-User", "Remote-Email", "X-Forwarded-For"} {
		if value := received.Header.Get(name); value != "" {
			t.Errorf("%s was forwarded: %q", name, value)
		}
	}
	if received.URL.String() != "/browser/page?a=b" || received.Host != testHost {
		t.Errorf("got %s on %s", received.URL, received.Host)
	}
}

func TestRequestsFromOtherOriginsAreRefused(t *testing.T) {
	s := newStack(t)
	origin := "https://" + testHost
	for name, test := range map[string]struct {
		method  string
		headers map[string]string
		status  int
	}{
		"another host":              {http.MethodGet, map[string]string{"Host": "other.example.test"}, http.StatusMisdirectedRequest},
		"link from another site":    {http.MethodGet, map[string]string{"Sec-Fetch-Site": "cross-site"}, http.StatusOK},
		"change from this site":     {http.MethodPost, map[string]string{"Sec-Fetch-Site": "same-origin", "Origin": origin}, http.StatusOK},
		"change from a sibling":     {http.MethodPost, map[string]string{"Sec-Fetch-Site": "same-site"}, http.StatusForbidden},
		"change from another site":  {http.MethodDelete, map[string]string{"Origin": "https://evil.test"}, http.StatusForbidden},
		"WebSocket without origin":  {http.MethodGet, map[string]string{"Upgrade": "websocket", "Connection": "Upgrade"}, http.StatusForbidden},
		"WebSocket from a sibling":  {http.MethodGet, map[string]string{"Upgrade": "WebSocket", "Connection": "Upgrade", "Origin": "https://other.example.test"}, http.StatusForbidden},
		"WebSocket from plain HTTP": {http.MethodGet, map[string]string{"Upgrade": "websocket", "Connection": "Upgrade", "Origin": "http://" + testHost}, http.StatusForbidden},
	} {
		test.headers["Cookie"] = validCookie
		if status, _ := s.send(t, test.method, browserPath, test.headers); status != test.status {
			t.Errorf("%s: got %d instead of %d", name, status, test.status)
		}
	}
}

// open opens a WebSocket and checks that it works.
func (s *stack) open(t *testing.T) (net.Conn, *bufio.Reader) {
	t.Helper()
	connection, err := (&net.Dialer{}).DialContext(t.Context(), "tcp", strings.TrimPrefix(s.gateway.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = connection.Close() })
	request := s.request(t, http.MethodGet, "/browser/api/websockets", map[string]string{
		"Cookie": validCookie, "Origin": "https://" + testHost, "Upgrade": "websocket", "Connection": "Upgrade",
	})
	if err := request.Write(connection); err != nil {
		t.Fatal(err)
	}
	reader := bufio.NewReader(connection)
	response, err := http.ReadResponse(reader, request)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusSwitchingProtocols {
		t.Fatalf("got %d", response.StatusCode)
	}
	if !echoes(connection, reader) {
		t.Fatal("the WebSocket does not work")
	}
	return connection, reader
}

func echoes(connection net.Conn, reader *bufio.Reader) bool {
	_ = connection.SetDeadline(time.Now().Add(2 * time.Second))
	if _, err := io.WriteString(connection, "hello\n"); err != nil {
		return false
	}
	line, err := reader.ReadString('\n')
	return err == nil && line == "hello\n"
}

// closes tells whether the gateway closes the connection.
func closes(connection net.Conn, reader *bufio.Reader) bool {
	_ = connection.SetDeadline(time.Now().Add(2 * time.Second))
	_, err := reader.ReadByte()
	return err != nil && !strings.Contains(err.Error(), "timeout")
}

func TestAWebSocketEndsWithItsSession(t *testing.T) {
	s := newStack(t)
	connection, reader := s.open(t)
	time.Sleep(100 * time.Millisecond)
	if !echoes(connection, reader) {
		t.Fatal("the WebSocket was closed during the session")
	}
	s.session.Store("another")
	if !closes(connection, reader) {
		t.Error("the WebSocket is still open after the session")
	}
}

func TestAWebSocketEndsIfItsSessionCannotBeChecked(t *testing.T) {
	s := newStack(t)
	connection, reader := s.open(t)
	s.loginStatus.Store(http.StatusBadGateway)
	if !closes(connection, reader) {
		t.Error("the WebSocket is still open")
	}
}

func TestReadConfig(t *testing.T) {
	valid := map[string]string{
		"ALTANA_HOST": testHost, "LOGIN_URL": "http://authelia:9091", "BROWSER_URL": "http://chromium:3000",
	}
	for name, change := range map[string]map[string]string{
		"":              {},
		"no host":       {"ALTANA_HOST": ""},
		"no login":      {"LOGIN_URL": ""},
		"wrong login":   {"LOGIN_URL": "http://[::1"},
		"wrong browser": {"BROWSER_URL": "chromium:3000"},
	} {
		for key, value := range valid {
			t.Setenv(key, value)
		}
		for key, value := range change {
			t.Setenv(key, value)
		}
		if _, err := readConfig(); (err == nil) != (name == "") {
			t.Errorf("%q: got %v", name, err)
		}
	}
}
