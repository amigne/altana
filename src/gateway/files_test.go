package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

const (
	testRetention           = 5 * time.Hour
	testIncompleteRetention = time.Hour
	testGrace               = 10 * time.Minute
)

// library is a files with a clock that the tests move.
type library struct {
	*files
	settings config
	// late is how far the clock is ahead of the real one, which dates the files.
	late time.Duration
}

func openLibrary(t *testing.T, settings config) *library {
	t.Helper()
	opened, err := openFiles(t.Context(), settings)
	if err != nil {
		t.Fatal(err)
	}
	l := &library{files: opened, settings: settings}
	l.now = func() time.Time { return time.Now().Add(l.late) }
	return l
}

func newLibrary(t *testing.T) *library {
	t.Helper()
	l := openLibrary(t, testConfig(t))
	t.Cleanup(func() { _ = l.close() })
	return l
}

func (l *library) downloads(name string) string {
	return filepath.Join(l.settings.downloadDirectory, name)
}

func (l *library) uploads(name string) string {
	return filepath.Join(l.settings.uploadDirectory, name)
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

// after moves the clock, looks at the directories and cleans them up.
func (l *library) after(t *testing.T, delay time.Duration) {
	t.Helper()
	l.late += delay
	for _, step := range []func() error{
		func() error { return l.scan(t.Context()) },
		func() error { return l.cleanup(t.Context()) },
	} {
		if err := step(); err != nil {
			t.Fatal(err)
		}
	}
}

// expect compares the records with "area:path" to state.
func (l *library) expect(t *testing.T, expected map[string]state) map[string]record {
	t.Helper()
	records, err := l.store.list(t.Context(), "")
	if err != nil {
		t.Fatal(err)
	}
	found, states := map[string]record{}, map[string]state{}
	for _, r := range records {
		found[r.area+":"+r.path], states[r.area+":"+r.path] = r, r.state
	}
	if !maps.Equal(states, expected) {
		t.Fatalf("got %v instead of %v", states, expected)
	}
	return found
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

func TestADownloadIsAvailableOnceComplete(t *testing.T) {
	l := newLibrary(t)
	if err := l.store.setBrowserUser(t.Context(), "tester"); err != nil {
		t.Fatal(err)
	}
	temporary := l.downloads("Unconfirmed 1.crdownload")
	write(t, temporary, "one")
	write(t, l.downloads(".org.chromium.Chromium.x"), "")
	write(t, l.uploads(".selkies-upload-x.part"), "part")
	l.after(t, time.Minute)
	l.expect(t, map[string]state{
		"download:Unconfirmed 1.crdownload": incomplete, "download:.org.chromium.Chromium.x": incomplete,
		"upload:.selkies-upload-x.part": incomplete,
	})

	for from, to := range map[string]string{
		temporary: l.downloads("report.pdf"), l.downloads(".org.chromium.Chromium.x"): l.downloads("empty.txt"),
		l.uploads(".selkies-upload-x.part"): l.uploads("a.txt"),
	} {
		if err := os.Rename(from, to); err != nil {
			t.Fatal(err)
		}
	}
	write(t, l.downloads("page_files/style.css"), "css")
	l.after(t, time.Minute)
	records := l.expect(t, map[string]state{
		"download:report.pdf": available, "download:empty.txt": available, "download:page_files/style.css": available,
		"upload:a.txt": available,
	})
	report := records["download:report.pdf"]
	if report.owner != "tester" || report.size != 3 {
		t.Errorf("got %+v", report)
	}
	// The clock is two minutes late, but the file was renamed now.
	if since := time.Since(report.completedAt); since < 0 || since > 10*time.Second {
		t.Errorf("completed %s ago", since)
	}
	if retention := report.expiresAt.Sub(report.completedAt); retention != testRetention {
		t.Errorf("expires after %s", retention)
	}
}

func TestAFileThatStillChangesIsNotOffered(t *testing.T) {
	l := newLibrary(t)
	path := l.downloads("growing.bin")
	write(t, path, "one")
	l.after(t, 0)
	l.expect(t, map[string]state{"download:growing.bin": incomplete})
	l.after(t, quietTime-500*time.Millisecond)
	write(t, path, "one two")
	l.after(t, time.Second)
	l.after(t, time.Second)
	l.expect(t, map[string]state{"download:growing.bin": incomplete})
	l.after(t, time.Second)
	first := l.expect(t, map[string]state{"download:growing.bin": available})["download:growing.bin"]

	// Another file with the same name is a new one.
	write(t, path, "something else")
	l.after(t, time.Second)
	second := l.expect(t, map[string]state{"download:growing.bin": available})["download:growing.bin"]
	if second.id <= first.id {
		t.Errorf("the identifier %d follows %d", second.id, first.id)
	}
}

func TestFilesExpireEvenAfterARestart(t *testing.T) {
	settings := testConfig(t)
	first := openLibrary(t, settings)
	write(t, first.downloads("a.txt"), "a")
	write(t, first.uploads("deep/er/b.txt"), "b")
	first.after(t, time.Minute)
	before := first.expect(t, map[string]state{"download:a.txt": available, "upload:deep/er/b.txt": available})
	if err := first.close(); err != nil {
		t.Fatal(err)
	}

	// Another retention only applies to the next files.
	settings.downloadRetention = 100 * time.Hour
	second := openLibrary(t, settings)
	defer func() { _ = second.close() }()
	second.after(t, testRetention-time.Minute)
	after := second.expect(t, map[string]state{"download:a.txt": available, "upload:deep/er/b.txt": available})
	if !reflect.DeepEqual(before, after) {
		t.Errorf("got %v instead of %v", after, before)
	}
	second.after(t, time.Minute+time.Second)
	second.expect(t, map[string]state{})
	if exists(second.downloads("a.txt")) || exists(second.uploads("deep")) {
		t.Error("something remains")
	}
	if !exists(settings.downloadDirectory) || !exists(settings.uploadDirectory) {
		t.Error("a directory itself was deleted")
	}
}

func TestIncompleteFilesAreRemovedWithoutActivity(t *testing.T) {
	l := newLibrary(t)
	active, stalled := l.downloads("active.crdownload"), l.downloads("stalled.crdownload")
	write(t, active, "a")
	write(t, stalled, "s")
	// A date in the future does not protect a file.
	future := time.Now().Add(1000 * time.Hour)
	if err := os.Chtimes(stalled, future, future); err != nil {
		t.Fatal(err)
	}
	l.after(t, 0)
	l.after(t, 50*time.Minute)
	write(t, active, "aa")
	l.after(t, 15*time.Minute)
	l.expect(t, map[string]state{"download:active.crdownload": incomplete})
	if exists(stalled) || !exists(active) {
		t.Error("the wrong file was deleted")
	}
	l.after(t, testIncompleteRetention)
	l.expect(t, map[string]state{})
}

func TestTheUserCanAlreadyHaveDeletedAFile(t *testing.T) {
	l := newLibrary(t)
	write(t, l.downloads("a.txt"), "a")
	l.after(t, time.Minute)
	if err := os.Remove(l.downloads("a.txt")); err != nil {
		t.Fatal(err)
	}
	l.late += testRetention
	if err := l.cleanup(t.Context()); err != nil {
		t.Fatal(err)
	}
	l.expect(t, map[string]state{})
}

func TestNothingOutsideIsReached(t *testing.T) {
	l := newLibrary(t)
	outside := t.TempDir()
	write(t, filepath.Join(outside, "secret.txt"), "secret")
	for link, target := range map[string]string{
		"file": filepath.Join(outside, "secret.txt"), "directory": outside, "relative": "../..", "broken": "nowhere",
	} {
		if err := os.Symlink(target, l.downloads(link)); err != nil {
			t.Fatal(err)
		}
	}
	if err := syscall.Mkfifo(l.downloads("pipe"), 0o600); err != nil {
		t.Fatal(err)
	}
	l.after(t, time.Minute)
	l.expect(t, map[string]state{})

	// A directory that becomes a link does not lead the deletion elsewhere.
	write(t, l.downloads("moved/secret.txt"), "secret")
	l.after(t, time.Minute)
	l.expect(t, map[string]state{"download:moved/secret.txt": available})
	if err := os.RemoveAll(l.downloads("moved")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, l.downloads("moved")); err != nil {
		t.Fatal(err)
	}
	l.late += testRetention
	if err := l.cleanup(t.Context()); err == nil {
		t.Error("the change went unnoticed")
	}
	if !exists(filepath.Join(outside, "secret.txt")) {
		t.Fatal("a file outside was deleted")
	}
	l.after(t, 0)
	l.expect(t, map[string]state{})
	left, err := os.ReadDir(l.settings.downloadDirectory)
	if err != nil || len(left) != 0 || !exists(filepath.Join(outside, "secret.txt")) {
		t.Errorf("%v remain, %v", left, err)
	}
}

func TestAnUnreadableDirectoryDoesNotProtectItsFiles(t *testing.T) {
	if os.Getuid() == 0 {
		t.Log("root reads everything: only the change of permissions is tested")
	}
	l := newLibrary(t)
	write(t, l.downloads("closed/a.txt"), "a")
	if err := os.Chmod(l.downloads("closed"), 0); err != nil {
		t.Fatal(err)
	}
	l.after(t, time.Minute)
	l.expect(t, map[string]state{"download:closed/a.txt": available})
	if info, err := os.Stat(l.downloads("closed")); err != nil || info.Mode().Perm() != 0o700 {
		t.Errorf("got %v, %v", info, err)
	}
}

func TestStrangeNames(t *testing.T) {
	l := newLibrary(t)
	names := []string{"a b", "é\n\"'<>", "..x", "-rf", "%2e%2e", "bad\xff"}
	for _, name := range names {
		write(t, l.downloads("d/"+name), "x")
	}
	l.after(t, time.Minute)
	expected := map[string]state{}
	for _, name := range names {
		expected["download:d/"+name] = available
	}
	expected["download:d/..x"] = incomplete
	l.expect(t, expected)
	l.after(t, testRetention)
	l.expect(t, map[string]state{})
}

func TestErrorsDoNotContainNames(t *testing.T) {
	_, err := os.Open("/private-name")
	if text := withoutPath(fmt.Errorf("context: %w", err)).Error(); strings.Contains(text, "private-name") {
		t.Error(text)
	}
}

func TestTheDatabaseOfANewerVersionIsRefused(t *testing.T) {
	settings := testConfig(t)
	l := openLibrary(t, settings)
	if _, err := l.store.db.ExecContext(t.Context(), "PRAGMA user_version = 1000"); err != nil {
		t.Fatal(err)
	}
	if err := l.close(); err != nil {
		t.Fatal(err)
	}
	if _, err := openFiles(t.Context(), settings); err == nil {
		t.Error("it was opened")
	}
}

func TestTheListOfFiles(t *testing.T) {
	s := newStack(t)
	write(t, s.library.downloads("a.txt"), "abc")
	write(t, s.library.downloads("b.crdownload"), "b")
	// The display opens: the next files belong to this user.
	s.open(t)
	s.library.after(t, time.Minute)
	if owner := s.library.expect(t, map[string]state{
		"download:a.txt": available, "download:b.crdownload": incomplete,
	})["download:a.txt"].owner; owner != "tester" {
		t.Errorf("the owner is %q", owner)
	}
	if status, _ := s.send(t, http.MethodGet, "/api/files", nil); status != http.StatusUnauthorized {
		t.Errorf("without session: got %d", status)
	}
	status, body := s.send(t, http.MethodGet, "/api/files", map[string]string{"Cookie": validCookie})
	var view struct {
		Now   time.Time
		Files []map[string]any
	}
	if err := json.Unmarshal([]byte(body), &view); err != nil || status != http.StatusOK || len(view.Files) != 2 {
		t.Fatalf("got %d %s, %v", status, body, err)
	}
	slices.SortFunc(view.Files, func(a, b map[string]any) int { return strings.Compare(fmt.Sprint(a["name"]), fmt.Sprint(b["name"])) })
	complete, partial := view.Files[0], view.Files[1]
	if complete["name"] != "a.txt" || complete["size"] != 3.0 || complete["state"] != "available" || complete["expiresAt"] == nil {
		t.Errorf("got %v", complete)
	}
	if _, dated := partial["expiresAt"]; dated || partial["state"] != "incomplete" {
		t.Errorf("got %v", partial)
	}
}
