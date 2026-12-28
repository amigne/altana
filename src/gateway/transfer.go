package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"mime"
	"net/http"
	"os"
	"path"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode"
)

var (
	errNotFound = errors.New("no such file")
	errChanged  = errors.New("the file has just changed")
)

// begin opens a file for a transfer, and protects it from its expiry until end is called.
func (f *files) begin(ctx context.Context, id int64) (record, *os.File, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	r, a, err := f.find(ctx, id)
	if err != nil {
		return r, nil, err
	}
	if a.name != "download" || r.state == incomplete {
		return r, nil, errNotFound
	}
	info, err := a.root.Lstat(r.path)
	if errors.Is(err, fs.ErrNotExist) || err == nil && !info.Mode().IsRegular() {
		return r, nil, errNotFound
	}
	if err != nil {
		return r, nil, withoutPath(err)
	}
	// If a link or a pipe takes the place of the file now, it is not followed and does not block the gateway.
	file, err := a.root.OpenFile(r.path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return r, nil, withoutPath(err)
	}
	info, err = file.Stat()
	if err == nil {
		var e entry
		if e, err = newEntry(r.path, info); err == nil && (e.content != r.content || !e.mode.IsRegular()) {
			err = errNotFound
		}
	}
	if err != nil {
		return r, nil, errors.Join(withoutPath(err), file.Close())
	}
	f.active[id]++
	f.transfers.Add(1)
	return r, file, nil
}

// end records what a transfer sent. Once every byte was sent, the grace period replaces the expiry (DT-1, DT-2, EX-5).
// Each later transfer starts it again, even if it fails (DT-3).
func (f *files) end(ctx context.Context, id int64, sent span) error {
	defer f.transfers.Done()
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.active[id]--; f.active[id] == 0 {
		delete(f.active, id)
	}
	r, _, err := f.find(ctx, id)
	if errors.Is(err, errNotFound) {
		return nil // The user deleted it in the meantime.
	}
	if err != nil {
		return err
	}
	r.sent = r.sent.with(sent)
	if r.state == available && r.sent.covers(r.size) && sent != noBytes {
		r.state = transferred
		slog.Info("A file was transferred", "file", r.id)
	}
	if r.state == transferred && f.deleteAfterTransfer {
		r.expiresAt = f.now().Add(f.grace)
	}
	return f.store.save(ctx, r)
}

// find returns a record and its directory. The caller holds mu.
func (f *files) find(ctx context.Context, id int64) (record, area, error) {
	records, err := f.store.list(ctx, "")
	if err != nil {
		return record{}, area{}, err
	}
	for _, r := range records {
		for _, a := range f.areas {
			if r.id == id && r.area == a.name {
				return r, a, nil
			}
		}
	}
	return record{}, area{}, errNotFound
}

func (f *files) serveContent(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	file, opened, err := f.begin(r.Context(), id)
	if err != nil {
		serveError(w, r, err)
		return
	}
	// A server may ignore ranges. Several ones in one answer are rare, and would be mixed with their descriptions.
	if strings.Contains(r.Header.Get("Range"), ",") {
		r.Header.Del("Range")
	}
	header := w.Header()
	header.Set("Content-Type", "application/octet-stream")
	header.Set("Content-Disposition", attachment(file.path))
	header.Set("Content-Security-Policy", "sandbox; default-src 'none'")
	header.Set("Cache-Control", "private, no-cache")
	// Lets a browser resume a download only if the file is still the same.
	header.Set("ETag", fmt.Sprintf(`"%d-%x"`, file.id, file.modifiedAt))
	counting := &countingWriter{ResponseWriter: w, stallTimeout: f.stallTimeout}
	http.ServeContent(counting, r, "", time.Unix(0, file.modifiedAt), opened)
	sent := counting.sent(file.size)
	if r.Method != http.MethodGet {
		sent = noBytes
	}
	// The request may be over, but its result must be recorded.
	err = errors.Join(opened.Close(), f.end(context.WithoutCancel(r.Context()), id, sent))
	if err != nil {
		slog.Error("The end of a transfer could not be recorded", "file", id, "error", err)
	}
}

// attachment makes a browser save the file under its name, and never display it (SE-7).
func attachment(name string) string {
	name = strings.Map(func(char rune) rune {
		if unicode.IsControl(char) || char == unicode.ReplacementChar || char == '\\' {
			return '_'
		}
		return char
	}, path.Base(name))
	return mime.FormatMediaType("attachment", map[string]string{"filename": name})
}

// noBytes is the result of a transfer that sent nothing. An empty file that was sent gives {0, 0}.
var noBytes = span{-1, -1}

// countingWriter notes which bytes of a file were sent, and gives up if the client accepts nothing for too long (EX-4).
type countingWriter struct {
	http.ResponseWriter
	stallTimeout time.Duration
	status       int
	written      int64
	failed       bool
}

func (c *countingWriter) WriteHeader(status int) {
	c.status = status
	c.ResponseWriter.WriteHeader(status)
}

func (c *countingWriter) Write(data []byte) (int, error) {
	if err := http.NewResponseController(c.ResponseWriter).SetWriteDeadline(time.Now().Add(c.stallTimeout)); err != nil {
		c.failed = true
		return 0, err
	}
	n, err := c.ResponseWriter.Write(data)
	c.written += int64(n)
	c.failed = c.failed || err != nil
	return n, err
}

// sent returns the bytes that were sent, once everything has been written.
func (c *countingWriter) sent(size int64) span {
	var start int64
	switch c.status {
	case http.StatusOK:
	case http.StatusPartialContent:
		if _, err := fmt.Sscanf(c.Header().Get("Content-Range"), "bytes %d-", &start); err != nil {
			return noBytes
		}
	default:
		return noBytes
	}
	// The last bytes may still be in a buffer. The connection can then serve other requests, without deadline.
	controller := http.NewResponseController(c.ResponseWriter)
	if err := errors.Join(controller.Flush(), controller.SetWriteDeadline(time.Time{})); err != nil {
		c.failed = true
	}
	end := start + c.written
	if c.failed {
		// The client certainly lacks the last byte. How much it lacks before is unknown, but it asks for all of it again.
		end = min(end, size-1)
	}
	if end < start {
		return noBytes
	}
	return span{start, end}
}

func (f *files) serveDeletion(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if err := f.delete(r.Context(), id); err != nil {
		serveError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (f *files) delete(ctx context.Context, id int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	r, a, err := f.find(ctx, id)
	if err != nil {
		return err
	}
	if err := f.remove(ctx, a, r); err != nil {
		return err
	}
	slog.Info("The user deleted a file", "file", id, "area", a.name)
	return nil
}
