package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// reason is the limit that stopped a file.
type reason string

const (
	fileSize  reason = "fileSize"
	totalSize reason = "totalSize"
	freeSpace reason = "freeSpace"
)

const (
	// Notices contain names of files, which are private: they stay in memory, for a limited time.
	noticeRetention = time.Hour
	maximumNotices  = 20
	// maximumChunk is a little more than what Selkies sends in one request.
	maximumChunk = 65 << 20
)

// notice tells the user why a file is not there.
type notice struct {
	ID     int64     `json:"id"`
	Area   string    `json:"area"`
	Name   string    `json:"name"`
	Reason reason    `json:"reason"`
	Limit  int64     `json:"limit"`
	At     time.Time `json:"at"`
}

// addNotice needs mu.
func (f *files) addNotice(a area, name string, why reason) {
	f.lastNotice++
	limit := map[reason]int64{fileSize: a.maxFile, totalSize: a.maxTotal, freeSpace: f.minFree}[why]
	f.notices = append(f.currentNotices(), notice{f.lastNotice, a.name, name, why, limit, f.now().UTC()})
	if len(f.notices) > maximumNotices {
		f.notices = f.notices[1:]
	}
	slog.Warn("A file reached a limit and was refused", "area", a.name, "limit", why)
}

// currentNotices needs mu.
func (f *files) currentNotices() []notice {
	f.notices = slices.DeleteFunc(f.notices, func(n notice) bool { return f.now().Sub(n.At) >= noticeRetention })
	return f.notices
}

func (f *files) serveDismissal(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.notices = slices.DeleteFunc(f.notices, func(n notice) bool { return n.ID == id })
	w.WriteHeader(http.StatusNoContent)
}

// availableSpace returns what remains on the disk of an area.
func availableSpace(a area) (int64, error) {
	directory, err := a.root.Open(".")
	if err != nil {
		return 0, withoutPath(err)
	}
	var disk syscall.Statfs_t
	err = syscall.Fstatfs(int(directory.Fd()), &disk)
	if err := errors.Join(err, directory.Close()); err != nil {
		return 0, err
	}
	return int64(disk.Bavail) * disk.Bsize, nil //nolint:gosec // No disk has that many blocks.
}

// arrival is a file that is being written, or was a moment ago. Only such files are removed because of a limit: a lower
// limit does not affect those that the user already has.
type arrival struct {
	area area
	record
}

// enforceLimits removes arrivals until every limit is respected (ST-1 to ST-3). The caller holds mu.
func (f *files) enforceLimits(ctx context.Context, arriving map[string]bool) error {
	if len(arriving) == 0 {
		return nil
	}
	records, err := f.store.list(ctx, "")
	if err != nil {
		return err
	}
	var arrivals []arrival
	totals := map[string]int64{}
	for _, r := range records {
		totals[r.area] += r.size
		for _, a := range f.areas {
			if a.name == r.area && arriving[r.area+"/"+r.path] {
				arrivals = append(arrivals, arrival{a, r})
			}
		}
	}
	// The largest one comes first: removing it is the most useful.
	slices.SortStableFunc(arrivals, func(a, b arrival) int { return int(min(max(b.size-a.size, -1), 1)) })
	var errs []error
	for _, one := range arrivals {
		why, err := f.exceeded(one.area, one.size, totals[one.area.name])
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if why == "" {
			continue
		}
		if err := f.remove(ctx, one.area, one.record); errors.Is(err, errChanged) {
			continue // The next scan will see it.
		} else if err != nil {
			errs = append(errs, err)
			continue
		}
		totals[one.area.name] -= one.size
		f.addNotice(one.area, one.path, why)
	}
	return errors.Join(errs...)
}

// exceeded returns the limit that a file does not respect, if any. The total and the disk already contain the file.
func (f *files) exceeded(a area, size, total int64) (reason, error) {
	if size > a.maxFile {
		return fileSize, nil
	}
	if total > a.maxTotal {
		return totalSize, nil
	}
	free, err := f.availableSpace(a)
	if err != nil {
		return "", err
	}
	if free < f.minFree {
		return freeSpace, nil
	}
	return "", nil
}

// removedFile is an incomplete file that no longer has a name. Chromium does not notice it and continues to write, which
// would fill the disk until the end of the download.
type removedFile struct {
	*os.File
	lastWrite time.Time
}

// empty releases the space of the removed files that are still being written. The caller holds mu.
func (f *files) empty() error {
	var errs []error
	f.removed = slices.DeleteFunc(f.removed, func(file *removedFile) bool {
		info, err := file.Stat()
		if err == nil && info.Size() > 0 {
			file.lastWrite = f.now()
			err = file.Truncate(0)
		}
		if err == nil && f.now().Sub(file.lastWrite) < f.incompleteRetention {
			return false
		}
		errs = append(errs, withoutPath(err), file.Close())
		return true
	})
	return errors.Join(errs...)
}

// limitUploads refuses an upload that would exceed a limit before it starts. What it lets through is checked like the
// downloads.
func (f *files) limitUploads(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != browserPath+"api/upload" {
			next.ServeHTTP(w, r)
			return
		}
		why, err := f.checkUpload(r)
		if err != nil {
			serveError(w, r, err)
			return
		}
		if why == "" {
			next.ServeHTTP(w, r)
			return
		}
		// A browser reads the answer once it has sent everything.
		_, _ = io.Copy(io.Discard, http.MaxBytesReader(w, r.Body, maximumChunk))
		status := http.StatusInsufficientStorage
		if why == fileSize {
			status = http.StatusRequestEntityTooLarge
		}
		language := "en"
		if strings.HasPrefix(r.Header.Get("Accept-Language"), "fr") {
			language = "fr"
		}
		http.Error(w, refusals[language][why], status)
	})
}

// refusals are shown by the page of Selkies.
var refusals = map[string]map[reason]string{
	"en": {
		fileSize:  "this file is too large.",
		totalSize: "there are too many files on the server. Delete some of them.",
		freeSpace: "the disk of the server is almost full.",
	},
	"fr": {
		fileSize:  "ce fichier est trop volumineux.",
		totalSize: "trop de fichiers sont sur le serveur. Supprimez-en.",
		freeSpace: "le disque du serveur est presque plein.",
	},
}

func (f *files) checkUpload(r *http.Request) (reason, error) {
	// Selkies sends large files in several requests, which announce the whole size.
	if offset := r.Header.Get("X-Upload-Offset"); offset != "" && offset != "0" {
		return "", nil
	}
	size := max(r.ContentLength, 0)
	if whole, err := strconv.ParseInt(r.Header.Get("X-Upload-Total"), 10, 64); err == nil {
		size = max(size, whole)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, a := range f.areas {
		if a.name != "upload" {
			continue
		}
		records, err := f.store.list(r.Context(), a.name)
		if err != nil {
			return "", err
		}
		total := size
		for _, record := range records {
			total += record.size
		}
		why, err := f.exceeded(a, size, total)
		if err != nil {
			return "", err
		}
		if why == "" {
			free, err := f.availableSpace(a)
			if err != nil {
				return "", err
			}
			if free-size < f.minFree {
				why = freeSpace
			}
		}
		if why != "" {
			name := r.Header.Get("X-Upload-Path")
			if decoded, err := url.PathUnescape(name); err == nil {
				name = decoded
			}
			f.addNotice(a, name, why)
		}
		return why, nil
	}
	return "", nil
}
