package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// offer makes a file available, and returns its record.
func (s *stack) offer(t *testing.T, name, text string) record {
	t.Helper()
	write(t, s.library.downloads(name), text)
	s.library.after(t, time.Minute)
	return s.get(t, name)
}

// get returns the record of a download, or an empty one if it is gone.
func (s *stack) get(t *testing.T, name string) record {
	t.Helper()
	records, err := s.library.store.list(t.Context(), "download")
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range records {
		if r.path == name {
			return r
		}
	}
	return record{}
}

func contentPath(r record) string { return fmt.Sprintf("/api/files/%d/content", r.id) }

// answer is what a client gets once a transfer has ended.
type answer struct {
	status int
	header http.Header
	body   string
}

// fetch transfers a file, with additional headers if the last argument is not nil.
func (s *stack) fetch(t *testing.T, r record, headers map[string]string) answer {
	t.Helper()
	request := s.request(t, http.MethodGet, contentPath(r), headers)
	request.Header.Set("Cookie", validCookie)
	response, err := http.DefaultTransport.RoundTrip(request)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	s.settle(t)
	return answer{response.StatusCode, response.Header, string(body)}
}

// settle waits until the results of the transfers are recorded.
func (s *stack) settle(t *testing.T) {
	t.Helper()
	for range 500 {
		s.library.mu.Lock()
		active := len(s.library.active)
		s.library.mu.Unlock()
		if active == 0 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("a transfer does not end")
}

func TestACompleteTransferStartsTheGracePeriod(t *testing.T) {
	s := newStack(t)
	r := s.offer(t, "report.pdf", "0123456789")
	got := s.fetch(t, r, nil)
	if got.status != http.StatusOK || got.body != "0123456789" {
		t.Fatalf("got %d %q", got.status, got.body)
	}
	for name, value := range map[string]string{
		"Content-Type": "application/octet-stream", "Content-Disposition": "attachment; filename=report.pdf",
		"Content-Length": "10", "Accept-Ranges": "bytes", "X-Content-Type-Options": "nosniff",
	} {
		if got.header.Get(name) != value {
			t.Errorf("%s is %q", name, got.header.Get(name))
		}
	}
	first := s.get(t, "report.pdf")
	if left := first.expiresAt.Sub(s.library.now()); first.state != transferred || left > testGrace || left < testGrace-time.Minute {
		t.Fatalf("got %s, %s left", first.state, left)
	}

	// Another transfer during the grace period starts it again.
	s.library.after(t, testGrace-time.Second)
	if got := s.fetch(t, r, nil); got.body != "0123456789" {
		t.Errorf("got %q", got.body)
	}
	s.library.after(t, testGrace-time.Second)
	if s.get(t, "report.pdf").state != transferred {
		t.Fatal("the file was deleted too early")
	}
	s.library.after(t, 2*time.Second)
	if exists(s.library.downloads("report.pdf")) || s.get(t, "report.pdf").id != 0 {
		t.Error("the file remains")
	}
	if got := s.fetch(t, r, nil); got.status != http.StatusNotFound {
		t.Errorf("got %d", got.status)
	}
}

func TestTheGracePeriodReplacesTheExpiry(t *testing.T) {
	s := newStack(t)
	r := s.offer(t, "a.txt", "a")
	s.library.after(t, testRetention-3*time.Minute)
	s.fetch(t, r, nil)
	s.library.after(t, 5*time.Minute)
	if s.get(t, "a.txt").state != transferred {
		t.Error("the file was deleted at its first expiry")
	}
}

func TestFilesCanBeKeptAfterTheirTransfer(t *testing.T) {
	s := newStack(t)
	s.library.deleteAfterTransfer = false
	r := s.offer(t, "a.txt", "a")
	s.fetch(t, r, nil)
	if after := s.get(t, "a.txt"); after.state != transferred || !after.expiresAt.Equal(r.expiresAt) {
		t.Errorf("got %+v", after)
	}
}

func TestATransferInParts(t *testing.T) {
	s := newStack(t)
	r := s.offer(t, "a.bin", "0123456789")
	for _, part := range []struct{ asked, expected string }{
		{"bytes=7-", "789"},
		{"bytes=0-2", "012"},
		{"bytes=1-4", "1234"},
	} {
		got := s.fetch(t, r, map[string]string{"Range": part.asked})
		if got.status != http.StatusPartialContent || got.body != part.expected {
			t.Errorf("%s: got %d %q", part.asked, got.status, got.body)
		}
		if state := s.get(t, "a.bin").state; state != available {
			t.Errorf("%s: the file is %s", part.asked, state)
		}
	}
	if got := s.fetch(t, r, map[string]string{"Range": "bytes=20-"}); got.status != http.StatusRequestedRangeNotSatisfiable {
		t.Errorf("got %d", got.status)
	}
	s.fetch(t, r, map[string]string{"Range": "bytes=5-6"})
	if state := s.get(t, "a.bin").state; state != transferred {
		t.Errorf("the file is %s after its last part", state)
	}

	// Several ranges in one request get the whole file, which counts too.
	r = s.offer(t, "b.bin", "0123456789")
	got := s.fetch(t, r, map[string]string{"Range": "bytes=0-1,4-5"})
	if got.status != http.StatusOK || got.body != "0123456789" || s.get(t, "b.bin").state != transferred {
		t.Errorf("several ranges: got %d %q", got.status, got.body)
	}
}

func TestOtherAnswersAreNotTransfers(t *testing.T) {
	s := newStack(t)
	empty, full := s.offer(t, "empty", ""), s.offer(t, "full", "full")
	for _, r := range []record{empty, full} {
		response, err := http.DefaultTransport.RoundTrip(s.request(t, http.MethodHead, contentPath(r), map[string]string{"Cookie": validCookie}))
		if err != nil {
			t.Fatal(err)
		}
		_ = response.Body.Close()
		s.settle(t)
		if s.get(t, r.path).state != available {
			t.Errorf("%s: HEAD counts as a transfer", r.path)
		}
	}
	if got := s.fetch(t, full, map[string]string{"If-None-Match": `*`}); got.status != http.StatusNotModified {
		t.Errorf("got %d", got.status)
	}
	if s.get(t, "full").state != available {
		t.Error("an answer without content counts as a transfer")
	}
	s.fetch(t, empty, nil)
	if s.get(t, "empty").state != transferred {
		t.Error("an empty file cannot be transferred")
	}
}

const big = 64 << 20

// offerBig makes a file that fits in no buffer available.
func (s *stack) offerBig(t *testing.T) record {
	t.Helper()
	path := s.library.downloads("big.bin")
	write(t, path, "")
	if err := os.Truncate(path, big); err != nil {
		t.Fatal(err)
	}
	s.library.after(t, time.Minute)
	return s.get(t, "big.bin")
}

// begin starts a transfer and reads its first bytes only.
func (s *stack) begin(t *testing.T, r record) *http.Response {
	t.Helper()
	response, err := (&http.Transport{DisableKeepAlives: true}).RoundTrip(
		s.request(t, http.MethodGet, contentPath(r), map[string]string{"Cookie": validCookie}))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.CopyN(io.Discard, response.Body, 1<<20); err != nil {
		t.Fatal(err)
	}
	return response
}

func TestAnInterruptedTransferCanBeResumed(t *testing.T) {
	s := newStack(t)
	s.library.stallTimeout = time.Minute
	r := s.offerBig(t)
	response := s.begin(t, r)
	_ = response.Body.Close()
	s.settle(t)
	if after := s.get(t, "big.bin"); after.state != available || !after.expiresAt.Equal(r.expiresAt) || len(after.sent) != 1 {
		t.Fatalf("got %+v", after)
	}
	etag := response.Header.Get("ETag")
	got := s.fetch(t, r, map[string]string{"Range": fmt.Sprintf("bytes=%d-", 1<<20), "If-Range": etag})
	if got.status != http.StatusPartialContent || len(got.body) != big-1<<20 {
		t.Errorf("got %d, %d bytes", got.status, len(got.body))
	}
	if state := s.get(t, "big.bin").state; state != transferred {
		t.Errorf("the file is %s", state)
	}
}

func TestExpiryWaitsForTransfers(t *testing.T) {
	s := newStack(t)
	s.library.stallTimeout = time.Minute
	r := s.offerBig(t)
	one, two := s.begin(t, r), s.begin(t, r)
	if status, body := s.send(t, http.MethodGet, "/api/files", map[string]string{"Cookie": validCookie}); status != http.StatusOK ||
		!strings.Contains(body, `"transferring":true`) {
		t.Errorf("got %d %s", status, body)
	}
	s.library.after(t, 2*testRetention)
	_ = one.Body.Close()
	s.library.after(t, time.Second)
	if n, err := io.Copy(io.Discard, two.Body); err != nil || n != big-1<<20 {
		t.Errorf("the transfer stopped after %d bytes: %v", n, err)
	}
	_ = two.Body.Close()
	s.settle(t)
	// It was complete, so the grace period begins although the file had expired.
	s.library.after(t, time.Second)
	if s.get(t, "big.bin").state != transferred {
		t.Error("the file was deleted during its transfer")
	}
}

func TestAStalledTransferStops(t *testing.T) {
	s := newStack(t)
	r := s.offerBig(t)
	response := s.begin(t, r)
	defer func() { _ = response.Body.Close() }()
	s.settle(t)
	s.library.after(t, testRetention)
	if exists(s.library.downloads("big.bin")) {
		t.Error("a client that reads nothing keeps the file")
	}
}

func TestAConnectionServesOtherRequestsAfterATransfer(t *testing.T) {
	s := newStack(t)
	r := s.offer(t, "a.txt", "a")
	client := &http.Transport{MaxConnsPerHost: 1}
	defer client.CloseIdleConnections()
	for range 2 {
		response, err := client.RoundTrip(s.request(t, http.MethodGet, contentPath(r), map[string]string{"Cookie": validCookie}))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.Copy(io.Discard, response.Body); err != nil {
			t.Fatal(err)
		}
		_ = response.Body.Close()
		// The deadline of the first transfer would have passed.
		time.Sleep(s.library.stallTimeout + 50*time.Millisecond)
	}
}

func TestSimultaneousTransfers(t *testing.T) {
	s := newStack(t)
	text := strings.Repeat("0123456789abcdef", 1<<16)
	records := []record{s.offer(t, "a", text+"a"), s.offer(t, "b", text+"b")}
	var clients sync.WaitGroup
	for i := range 8 {
		clients.Go(func() {
			r := records[i%2]
			response, err := http.DefaultTransport.RoundTrip(s.request(t, http.MethodGet, contentPath(r), map[string]string{"Cookie": validCookie}))
			if err != nil {
				t.Error(err)
				return
			}
			defer func() { _ = response.Body.Close() }()
			if body, err := io.ReadAll(response.Body); err != nil || string(body) != text+r.path {
				t.Errorf("client %d got %d bytes, %v", i, len(body), err)
			}
		})
	}
	clients.Wait()
	s.settle(t)
	for _, r := range records {
		if s.get(t, r.path).state != transferred {
			t.Errorf("%s is not transferred", r.path)
		}
	}
}

func TestMemoryDoesNotDependOnTheSize(t *testing.T) {
	s := newStack(t)
	r := s.offerBig(t)
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	response := s.begin(t, r)
	if _, err := io.Copy(io.Discard, response.Body); err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	runtime.ReadMemStats(&after)
	if used := after.TotalAlloc - before.TotalAlloc; used > big/16 {
		t.Errorf("%d bytes were allocated", used)
	}
}

func TestOnlyCompleteDownloadsAreSent(t *testing.T) {
	s := newStack(t)
	write(t, s.library.downloads("partial.crdownload"), "partial")
	write(t, s.library.uploads("upload.txt"), "upload")
	r := s.offer(t, "a.txt", "a")
	records, err := s.library.store.list(t.Context(), "")
	if err != nil || len(records) != 3 {
		t.Fatalf("got %v, %v", records, err)
	}
	for _, other := range records {
		if got := s.fetch(t, other, nil); (got.status == http.StatusOK) != (other.id == r.id) {
			t.Errorf("%s: got %d", other.path, got.status)
		}
	}
	for _, id := range []string{"0", "-1", "99", "x", "..%2f1", "99999999999999999999"} {
		if status, _ := s.send(t, http.MethodGet, "/api/files/"+id+"/content", map[string]string{"Cookie": validCookie}); status != http.StatusNotFound {
			t.Errorf("%s: got %d", id, status)
		}
	}
	if status, _ := s.send(t, http.MethodGet, contentPath(r), nil); status != http.StatusUnauthorized {
		t.Errorf("without session: got %d", status)
	}
}

func TestAReplacedFileIsNotSent(t *testing.T) {
	outside := filepath.Join(t.TempDir(), "secret.txt")
	write(t, outside, "secret")
	for name, replace := range map[string]func(path string) error{
		"link":    func(path string) error { return os.Symlink(outside, path) },
		"inside":  func(path string) error { return os.Symlink("other.txt", path) },
		"pipe":    func(path string) error { return syscall.Mkfifo(path, 0o600) },
		"another": func(path string) error { return os.WriteFile(path, []byte("another"), 0o600) },
		"missing": func(string) error { return nil },
	} {
		s := newStack(t)
		write(t, s.library.downloads("other.txt"), "other")
		r := s.offer(t, "a.txt", "a")
		if err := os.Remove(s.library.downloads("a.txt")); err != nil {
			t.Fatal(err)
		}
		if err := replace(s.library.downloads("a.txt")); err != nil {
			t.Fatal(err)
		}
		if got := s.fetch(t, r, nil); got.status != http.StatusNotFound {
			t.Errorf("%s: got %d %q", name, got.status, got.body)
		}
	}
}

func TestNamesInHeaders(t *testing.T) {
	for name, expected := range map[string]string{
		"a.txt":               "attachment; filename=a.txt",
		"folder/b c.txt":      `attachment; filename="b c.txt"`,
		"é.txt":               "attachment; filename*=utf-8''%C3%A9.txt",
		"a\r\nSet-Cookie: x":  `attachment; filename="a__Set-Cookie: x"`,
		`"; filename=evil`:    `attachment; filename="\"; filename=evil"`,
		"bad\xff\\..\\up.txt": "attachment; filename=bad__.._up.txt",
	} {
		if value := attachment(name); value != expected {
			t.Errorf("%q: got %s", name, value)
		}
	}
}

func TestDeletionByTheUser(t *testing.T) {
	s := newStack(t)
	r := s.offer(t, "a.txt", "a")
	path := fmt.Sprintf("/api/files/%d", r.id)
	session := map[string]string{"Cookie": validCookie, "Origin": "https://evil.test"}
	if status, _ := s.send(t, http.MethodDelete, path, session); status != http.StatusForbidden || !exists(s.library.downloads("a.txt")) {
		t.Errorf("from another site: got %d", status)
	}
	session["Origin"] = "https://" + testHost
	if status, _ := s.send(t, http.MethodDelete, path, session); status != http.StatusNoContent || exists(s.library.downloads("a.txt")) {
		t.Errorf("got %d", status)
	}
	if status, _ := s.send(t, http.MethodDelete, path, session); status != http.StatusNotFound {
		t.Errorf("the second time: got %d", status)
	}

	// An incomplete file changes all the time, but can be deleted. A complete one that changed cannot.
	write(t, s.library.downloads("b.crdownload"), "b")
	c := s.offer(t, "c.txt", "c")
	write(t, s.library.downloads("b.crdownload"), "more")
	write(t, s.library.downloads("c.txt"), "changed")
	if err := s.library.delete(t.Context(), s.get(t, "b.crdownload").id); err != nil || exists(s.library.downloads("b.crdownload")) {
		t.Errorf("got %v", err)
	}
	if status, _ := s.send(t, http.MethodDelete, fmt.Sprintf("/api/files/%d", c.id), session); status != http.StatusConflict {
		t.Errorf("got %d", status)
	}

	// A deletion does not disturb a transfer.
	big := s.offerBig(t)
	response := s.begin(t, big)
	if err := s.library.delete(t.Context(), big.id); err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(io.Discard, response.Body); err != nil {
		t.Error(err)
	}
	_ = response.Body.Close()
	s.settle(t)
	if s.get(t, "big.bin").id != 0 {
		t.Error("the record came back")
	}
}
