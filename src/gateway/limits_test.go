package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"
	"syscall"
	"testing"
	"time"
)

func limited(t *testing.T, change func(*config)) *library {
	t.Helper()
	settings := testConfig(t)
	change(&settings)
	l := openLibrary(t, settings)
	t.Cleanup(func() { _ = l.close() })
	return l
}

func (l *library) expectNotices(t *testing.T, expected ...string) {
	t.Helper()
	found := []string{}
	for _, n := range l.currentNotices() {
		found = append(found, n.Area+" "+n.Name+" "+string(n.Reason))
	}
	if strings.Join(found, "\n") != strings.Join(expected, "\n") {
		t.Fatalf("got the notices %q instead of %q", found, expected)
	}
}

func TestAFileThatIsTooLargeIsRemoved(t *testing.T) {
	l := limited(t, func(c *config) { c.downloadMaxFile, c.uploadMaxFile = 10, 20 })
	write(t, l.downloads("a.crdownload"), strings.Repeat("a", 10))
	write(t, l.downloads("at once.txt"), strings.Repeat("a", 11))
	write(t, l.uploads("b.txt"), strings.Repeat("a", 20))
	write(t, l.uploads(".c.part"), strings.Repeat("a", 21))
	l.after(t, 0)
	l.expect(t, map[string]state{"download:a.crdownload": incomplete, "upload:b.txt": incomplete})
	l.expectNotices(t, "upload .c.part fileSize", "download at once.txt fileSize")
	write(t, l.downloads("a.crdownload"), strings.Repeat("a", 11))
	l.after(t, time.Second)
	if exists(l.downloads("a.crdownload")) || exists(l.downloads("at once.txt")) || exists(l.uploads(".c.part")) {
		t.Error("a file that is too large remains")
	}
	l.after(t, noticeRetention)
	l.expectNotices(t)
}

func TestTheTotalSizeIsLimited(t *testing.T) {
	l := limited(t, func(c *config) { c.downloadMaxTotal = 100 })
	write(t, l.downloads("old.txt"), strings.Repeat("a", 60))
	l.after(t, time.Minute)
	write(t, l.downloads("small.crdownload"), strings.Repeat("a", 5))
	write(t, l.downloads("large.crdownload"), strings.Repeat("a", 36))
	write(t, l.uploads("other.part"), strings.Repeat("a", 200))
	l.after(t, 0)
	// What the user already has remains, and so does a smaller file that respects the limit.
	l.expect(t, map[string]state{
		"download:old.txt": available, "download:small.crdownload": incomplete, "upload:other.part": available,
	})
	l.expectNotices(t, "download large.crdownload totalSize")
}

func TestALowerLimitKeepsTheFilesOfTheUser(t *testing.T) {
	l := newLibrary(t)
	write(t, l.downloads("a.txt"), "content")
	l.after(t, time.Minute)
	for i := range l.areas {
		l.areas[i].maxFile, l.areas[i].maxTotal = 1, 1
	}
	l.minFree = 1 << 60
	l.after(t, time.Second)
	l.expect(t, map[string]state{"download:a.txt": available})
}

func TestTheReserveOfTheDiskHolds(t *testing.T) {
	l := newLibrary(t)
	l.minFree = 100
	// A disk of 150 bytes that contains nothing else.
	l.availableSpace = func(area) (int64, error) {
		free := int64(150)
		for _, path := range []string{l.downloads("a.crdownload"), l.downloads("b.crdownload"), l.uploads("c.part")} {
			if info, err := os.Stat(path); err == nil {
				free -= info.Size()
			}
		}
		return free, nil
	}
	write(t, l.downloads("a.crdownload"), strings.Repeat("a", 20))
	write(t, l.downloads("b.crdownload"), strings.Repeat("a", 25))
	l.after(t, 0)
	l.expectNotices(t)
	write(t, l.downloads("b.crdownload"), strings.Repeat("a", 31))
	l.after(t, 0)
	l.expect(t, map[string]state{"download:a.crdownload": incomplete})
	l.expectNotices(t, "download b.crdownload freeSpace")

	l.availableSpace = func(area) (int64, error) { return 0, errors.New("no answer") }
	if err := l.scan(t.Context()); err == nil {
		t.Error("the disk does not answer, and nobody is told")
	}
}

func TestTheSpaceOfTheDiskIsRead(t *testing.T) {
	l := newLibrary(t)
	if free, err := availableSpace(l.areas[0]); err != nil || free < 1<<20 {
		t.Errorf("got %d, %v", free, err)
	}
}

// Chromium continues to write to a file that was deleted.
func TestARemovedFileUsesNoSpace(t *testing.T) {
	l := limited(t, func(c *config) { c.downloadMaxFile = 100_000 })
	file, err := os.Create(l.downloads("a.crdownload"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()
	blocks := func() int64 {
		info, err := file.Stat()
		if err != nil {
			t.Fatal(err)
		}
		system, _ := info.Sys().(*syscall.Stat_t)
		return system.Blocks
	}
	for range 3 {
		if _, err := file.Write(make([]byte, 200_000)); err != nil {
			t.Fatal(err)
		}
		if blocks() == 0 {
			t.Skip("this disk does not count its blocks immediately")
		}
		l.after(t, time.Second)
		if blocks() != 0 {
			t.Error("the removed file still uses the disk")
		}
	}
	l.expectNotices(t, "download a.crdownload fileSize")
	if len(l.removed) != 1 {
		t.Fatalf("%d removed files are followed", len(l.removed))
	}
	l.after(t, testIncompleteRetention)
	if len(l.removed) != 0 {
		t.Error("a file that nobody writes is still open")
	}
}

func TestUploadsAreRefusedBeforeTheyStart(t *testing.T) {
	s := newStack(t)
	s.library.areas[1].maxFile, s.library.areas[1].maxTotal = 100, 150
	s.library.minFree = 1000
	free := int64(5000)
	s.library.availableSpace = func(area) (int64, error) { return free, nil }
	write(t, s.library.uploads("old.txt"), strings.Repeat("a", 60))
	s.library.after(t, time.Minute)

	upload := func(size int, headers map[string]string) (int, string) {
		t.Helper()
		request, err := http.NewRequestWithContext(t.Context(), http.MethodPost, s.gateway.URL+"/browser/api/upload",
			strings.NewReader(strings.Repeat("a", size)))
		if err != nil {
			t.Fatal(err)
		}
		request.Host = testHost
		request.Header.Set("Cookie", validCookie)
		request.Header.Set("X-Upload-Path", "caf%C3%A9.txt")
		for name, value := range headers {
			request.Header.Set(name, value)
		}
		return s.answer(t, request)
	}
	french := map[string]string{"Accept-Language": "fr-CH,fr;q=0.9"}
	for _, test := range []struct {
		name    string
		size    int
		free    int64
		headers map[string]string
		status  int
		text    string
	}{
		{"small", 90, 5000, nil, http.StatusOK, "remote browser"},
		{"too large", 101, 5000, french, http.StatusRequestEntityTooLarge, "ce fichier est trop volumineux"},
		{
			"too large in parts", 10, 5000,
			map[string]string{"X-Upload-Total": "101", "X-Upload-Offset": "0"},
			http.StatusRequestEntityTooLarge, "too large",
		},
		{"the next part", 10, 5000, map[string]string{"X-Upload-Total": "101", "X-Upload-Offset": "10"}, http.StatusOK, ""},
		{"too many", 91, 5000, nil, http.StatusInsufficientStorage, "too many files"},
		{"disk", 50, 1049, nil, http.StatusInsufficientStorage, "almost full"},
		{"enough disk", 50, 1050, nil, http.StatusOK, ""},
	} {
		free = test.free
		if status, body := upload(test.size, test.headers); status != test.status || !strings.Contains(body, test.text) {
			t.Errorf("%s: got %d %q", test.name, status, body)
		}
	}
	s.library.expectNotices(t, "upload café.txt fileSize", "upload café.txt fileSize", "upload café.txt totalSize",
		"upload café.txt freeSpace")

	_, body := s.send(t, http.MethodGet, "/api/files", map[string]string{"Cookie": validCookie})
	var view struct{ Notices []notice }
	if err := json.Unmarshal([]byte(body), &view); err != nil || len(view.Notices) != 4 || view.Notices[0].Limit != 100 {
		t.Fatalf("got %s, %v", body, err)
	}
	if status, _ := s.send(t, http.MethodDelete, "/api/notices/1", map[string]string{"Cookie": validCookie}); status != 204 {
		t.Errorf("a notice cannot be closed: %d", status)
	}
	if len(s.library.notices) != 3 {
		t.Error("the notice is still there")
	}
}

func TestSizes(t *testing.T) {
	for text, expected := range map[string]int64{"1": 1, "5g": 5 << 30, "20G": 20 << 30, "3k": 3072, "2m": 2 << 20, "1t": 1 << 40} {
		t.Setenv("SIZE", text)
		if size, err := readSize("SIZE", "1"); err != nil || size != expected {
			t.Errorf("%s: got %d, %v", text, size, err)
		}
	}
	for _, text := range []string{"0", "-1", "g", "5gb", "1.5g", "9999999t", "five"} {
		t.Setenv("SIZE", text)
		if size, err := readSize("SIZE", "1"); err == nil {
			t.Errorf("%s: got %d", text, size)
		}
	}
}
