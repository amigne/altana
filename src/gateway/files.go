package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	// scanInterval is the time between two looks at the directories. A look costs one system call per file.
	scanInterval = time.Second
	// quietTime is how long a file must stay the same before it is complete. Chromium and Selkies rename a file once it is
	// complete, but other ways of writing one may not.
	quietTime = 2 * time.Second
)

// area is one of the two directories. Everything goes through root, which cannot reach anything outside, even through a
// symbolic link (EX-8, SE-6).
type area struct {
	name      string
	root      *os.Root
	retention time.Duration
	// The largest size of a file, and of all of them.
	maxFile, maxTotal int64
}

// files follows what Chromium and Selkies write, and deletes it when its time has come.
type files struct {
	store               *store
	areas               []area
	incompleteRetention time.Duration
	// grace is the time between a complete transfer and the deletion of the file, if deleteAfterTransfer is set.
	grace               time.Duration
	deleteAfterTransfer bool
	// stallTimeout is how long a client may accept nothing before its transfer is stopped.
	stallTimeout time.Duration
	now          func() time.Time
	// mu makes a look at the directories, and what depends on it, one operation.
	mu sync.Mutex
	// active counts the transfers of each file.
	active    map[int64]int
	transfers sync.WaitGroup
	// minFree is how much of the disk must remain free.
	minFree        int64
	availableSpace func(area) (int64, error)
	removed        []*removedFile
	notices        []notice
	lastNotice     int64
}

func openFiles(ctx context.Context, c config) (*files, error) {
	f := &files{
		incompleteRetention: c.incompleteRetention, grace: c.transferGrace, deleteAfterTransfer: c.deleteAfterTransfer,
		stallTimeout: c.stallTimeout, now: time.Now, active: map[int64]int{},
		minFree: c.minFreeSpace, availableSpace: availableSpace,
	}
	for _, one := range []struct {
		name, directory string
		retention       time.Duration
		maxFile         int64
		maxTotal        int64
	}{
		{"download", c.downloadDirectory, c.downloadRetention, c.downloadMaxFile, c.downloadMaxTotal},
		{"upload", c.uploadDirectory, c.uploadRetention, c.uploadMaxFile, c.uploadMaxTotal},
	} {
		root, err := os.OpenRoot(one.directory)
		if err != nil {
			return nil, errors.Join(err, f.close())
		}
		f.areas = append(f.areas, area{one.name, root, one.retention, one.maxFile, one.maxTotal})
	}
	var err error
	if f.store, err = openStore(ctx, c.database); err != nil {
		return nil, errors.Join(err, f.close())
	}
	return f, nil
}

// close waits for the last transfers: the server must have stopped.
func (f *files) close() error {
	f.transfers.Wait()
	var errs []error
	for _, a := range f.areas {
		errs = append(errs, a.root.Close())
	}
	for _, file := range f.removed {
		errs = append(errs, file.Close())
	}
	if f.store != nil {
		errs = append(errs, f.store.close())
	}
	return errors.Join(errs...)
}

// watch follows the directories until ctx is cancelled.
func (f *files) watch(ctx context.Context, cleanupInterval time.Duration) {
	scan, cleanup := time.NewTicker(scanInterval), time.NewTicker(cleanupInterval)
	defer scan.Stop()
	defer cleanup.Stop()
	work := func(name string, do func(context.Context) error) {
		if err := do(ctx); err != nil && ctx.Err() == nil {
			slog.Error("The files could not be processed", "step", name, "error", err)
		}
	}
	work("scan", f.scan)
	work("cleanup", f.cleanup)
	for {
		select {
		case <-ctx.Done():
			return
		case <-scan.C:
			work("scan", f.scan)
		case <-cleanup.C:
			work("cleanup", f.cleanup)
		}
	}
}

// entry is something in a directory, seen without following symbolic links.
type entry struct {
	path string
	mode fs.FileMode
	content
	// statusChangedAt is set by the kernel only. For a complete file, it is when it got its final name.
	statusChangedAt time.Time
}

func newEntry(path string, info fs.FileInfo) (entry, error) {
	system, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return entry{}, errors.New("the file system does not give the identity of files")
	}
	return entry{
		path: path,
		mode: info.Mode(),
		content: content{
			inode: int64(system.Ino), //nolint:gosec // Only compared with itself.
			size:  info.Size(), modifiedAt: info.ModTime().UnixNano(),
		},
		statusChangedAt: time.Unix(system.Ctim.Unix()),
	}, nil
}

// entries returns everything in a directory and below, each directory after its content.
func (a area) entries(directory string) ([]entry, error) {
	opened, err := a.root.Open(directory)
	if err != nil {
		return nil, withoutPath(err)
	}
	names, err := opened.Readdirnames(-1)
	if err := errors.Join(err, opened.Close()); err != nil {
		return nil, withoutPath(err)
	}
	var found []entry
	for _, name := range names {
		name = path.Join(directory, name)
		info, err := a.root.Lstat(name)
		if errors.Is(err, fs.ErrNotExist) {
			continue // It was renamed or deleted in the meantime.
		}
		if err != nil {
			return nil, withoutPath(err)
		}
		if info.IsDir() {
			// Something in the remote browser could make a directory unreadable, to keep its files.
			if info.Mode().Perm()&0o700 != 0o700 {
				if err := a.root.Chmod(name, 0o700); err != nil {
					return nil, withoutPath(err)
				}
			}
			inside, err := a.entries(name)
			if err != nil && !errors.Is(err, fs.ErrNotExist) {
				return nil, err
			}
			found = append(found, inside...)
		}
		one, err := newEntry(name, info)
		if err != nil {
			return nil, err
		}
		found = append(found, one)
	}
	return found, nil
}

// isTemporary recognises the names that Chromium and Selkies give to files that are not complete. Chromium removes the
// dot at the beginning of the names that websites give.
func isTemporary(name string) bool {
	name = path.Base(name)
	return strings.HasPrefix(name, ".") || strings.HasSuffix(name, ".crdownload") || strings.HasSuffix(name, ".crswap")
}

// scan compares the directories with the records.
func (f *files) scan(ctx context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	owner, err := f.store.browserUser(ctx)
	if err != nil {
		return err
	}
	var errs []error
	arriving := map[string]bool{}
	for _, a := range f.areas {
		if err := f.scanArea(ctx, a, owner, arriving); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", a.name, err))
		}
	}
	return errors.Join(append(errs, f.enforceLimits(ctx, arriving), f.empty())...)
}

// scanArea adds to arriving what is not complete, or was not at the last scan.
func (f *files) scanArea(ctx context.Context, a area, owner string, arriving map[string]bool) error {
	entries, err := a.entries(".")
	if err != nil {
		return err
	}
	known, err := f.store.list(ctx, a.name)
	if err != nil {
		return err
	}
	records := make(map[string]record, len(known))
	for _, r := range known {
		records[r.path] = r
	}
	now := f.now()
	for _, e := range entries {
		if !e.mode.IsRegular() {
			continue
		}
		r, exists := records[e.path]
		delete(records, e.path)
		if exists && r.state != incomplete && r.content != e.content {
			// Another file has taken its place.
			if err := f.store.forget(ctx, r.id); err != nil {
				return err
			}
			exists = false
		}
		if !exists || r.state == incomplete {
			arriving[a.name+"/"+e.path] = true
		}
		updated := r
		if !exists {
			updated = record{
				area: a.name, path: e.path, owner: owner, state: incomplete, content: e.content,
				changedAt: earliest(time.Unix(0, e.modifiedAt), now),
			}
		} else if r.content != e.content {
			updated.content, updated.changedAt = e.content, now
		}
		if updated.state == incomplete && !isTemporary(e.path) && now.Sub(updated.changedAt) >= quietTime {
			updated.state = available
			updated.completedAt = earliest(e.statusChangedAt, now)
			updated.expiresAt = updated.completedAt.Add(a.retention)
		}
		if !exists || updated.content != r.content || updated.state != r.state {
			if err := f.store.save(ctx, updated); err != nil {
				return err
			}
		}
	}
	// What remains no longer exists.
	for _, r := range records {
		if err := f.store.forget(ctx, r.id); err != nil {
			return err
		}
	}
	return nil
}

func earliest(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}

// cleanup deletes what has expired.
func (f *files) cleanup(ctx context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	var errs []error
	for _, a := range f.areas {
		if err := f.cleanupArea(ctx, a); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", a.name, err))
		}
	}
	return errors.Join(errs...)
}

func (f *files) cleanupArea(ctx context.Context, a area) error {
	records, err := f.store.list(ctx, a.name)
	if err != nil {
		return err
	}
	now := f.now()
	// One file that cannot be deleted does not protect the others.
	var errs []error
	for _, r := range records {
		expiry := r.expiresAt
		if r.state == incomplete {
			expiry = r.changedAt.Add(f.incompleteRetention)
		}
		if now.Before(expiry) || f.active[r.id] > 0 {
			continue
		}
		if err := f.remove(ctx, a, r); errors.Is(err, errChanged) {
			continue // The next scan will see it.
		} else if err != nil {
			errs = append(errs, err)
			continue
		}
		slog.Info("A file expired and was deleted", "file", r.id, "area", a.name, "state", r.state)
	}
	entries, err := a.entries(".")
	if err != nil {
		return errors.Join(append(errs, err)...)
	}
	for _, e := range entries {
		// Links and special files are never offered. A directory is removed only if it is empty.
		if e.mode.IsRegular() || now.Sub(e.statusChangedAt) < f.incompleteRetention {
			continue
		}
		if err := a.root.Remove(e.path); err != nil && !errors.Is(err, syscall.ENOTEMPTY) && !errors.Is(err, fs.ErrNotExist) {
			errs = append(errs, withoutPath(err))
		}
	}
	return errors.Join(errs...)
}

// remove deletes a file, then its record. The caller holds mu.
func (f *files) remove(ctx context.Context, a area, r record) error {
	info, err := a.root.Lstat(r.path)
	if err == nil {
		var e entry
		if e, err = newEntry(r.path, info); err != nil {
			return err
		}
		// An incomplete file changes all the time.
		if e.inode != r.inode || r.state != incomplete && e.content != r.content {
			return errChanged
		}
		var file *os.File
		if r.state == incomplete {
			file = a.openForRemoval(r)
		}
		err = a.root.Remove(r.path)
		if file != nil {
			f.removed = append(f.removed, &removedFile{file, f.now()})
			err = errors.Join(err, f.empty())
		}
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return withoutPath(err)
	}
	return f.store.forget(ctx, r.id)
}

// openForRemoval returns nil if the file cannot be opened, for example because it is no longer the same.
func (a area) openForRemoval(r record) *os.File {
	file, err := a.root.OpenFile(r.path, os.O_WRONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil
	}
	info, err := file.Stat()
	if err == nil {
		var e entry
		if e, err = newEntry(r.path, info); err == nil && e.inode == r.inode {
			return file
		}
	}
	_ = file.Close()
	return nil
}

// withoutPath removes the name of the file from an error, because names are private.
func withoutPath(err error) error {
	var pathError *fs.PathError
	if errors.As(err, &pathError) {
		return fmt.Errorf("%s: %w", pathError.Op, pathError.Err)
	}
	return err
}
