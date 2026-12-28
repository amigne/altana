package main

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"time"

	_ "modernc.org/sqlite" // The driver of the database.
)

//go:embed migrations/*.sql
var migrations embed.FS

type state string

const (
	incomplete  state = "incomplete"
	available   state = "available"
	transferred state = "transferred"
)

// record is what the gateway knows about a file.
type record struct {
	id    int64
	area  string
	path  string
	owner string
	state state
	content
	changedAt, completedAt, expiresAt time.Time
	sent                              ranges
}

// content tells whether a file is still the same one.
type content struct {
	inode, size int64
	modifiedAt  int64
}

type store struct{ db *sql.DB }

// openStore opens the database, and brings its schema up to date.
func openStore(ctx context.Context, path string) (*store, error) {
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=journal_mode(WAL)&_pragma=synchronous(FULL)&_txlock=immediate")
	if err != nil {
		return nil, err
	}
	// The gateway is alone with its database, and its queries are short.
	db.SetMaxOpenConns(1)
	s := &store{db}
	if err := s.migrate(ctx); err != nil {
		return nil, errors.Join(fmt.Errorf("the database cannot be used: %w", err), db.Close())
	}
	return s, nil
}

func (s *store) close() error { return s.db.Close() }

// migrate applies the files of migrations/ that were not applied yet. The number of the last one is kept in the database.
func (s *store) migrate(ctx context.Context) error {
	files, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return err
	}
	var version int
	if err := s.db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version > len(files) {
		return fmt.Errorf("it comes from a newer version of Altana (%d instead of %d)", version, len(files))
	}
	for i, file := range files[version:] {
		script, err := migrations.ReadFile(file)
		if err != nil {
			return err
		}
		err = s.transaction(ctx, func(tx *sql.Tx) error {
			// PRAGMA accepts no parameter.
			_, err := tx.ExecContext(ctx, fmt.Sprintf("%s\nPRAGMA user_version = %d;", script, version+i+1))
			return err
		})
		if err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
	}
	return nil
}

func (s *store) transaction(ctx context.Context, change func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := change(tx); err != nil {
		return errors.Join(err, tx.Rollback())
	}
	return tx.Commit()
}

// list returns the records of an area, or all of them if area is empty, in order of appearance.
func (s *store) list(ctx context.Context, area string) (records []record, err error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, area, path, owner, state, inode, size, modified_at, changed_at,
		completed_at, expires_at, sent FROM files WHERE ? IN ('', area) ORDER BY id`, area)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	for rows.Next() {
		var r record
		var changed, completed, expires int64
		if err := rows.Scan(&r.id, &r.area, &r.path, &r.owner, &r.state, &r.inode, &r.size, &r.modifiedAt, &changed,
			&completed, &expires, &r.sent); err != nil {
			return nil, err
		}
		r.changedAt, r.completedAt, r.expiresAt = time.Unix(0, changed), time.Unix(0, completed), time.Unix(0, expires)
		records = append(records, r)
	}
	return records, rows.Err()
}

// save adds a record without id, or changes the one that has this id.
func (s *store) save(ctx context.Context, r record) error {
	var id any
	if r.id != 0 {
		id = r.id
	}
	var completed, expires int64
	if r.state != incomplete {
		completed, expires = r.completedAt.UnixNano(), r.expiresAt.UnixNano()
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO files (id, area, path, owner, state, inode, size, modified_at, changed_at,
		completed_at, expires_at, sent) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (id) DO UPDATE SET state = excluded.state, inode = excluded.inode, size = excluded.size,
		modified_at = excluded.modified_at, changed_at = excluded.changed_at, completed_at = excluded.completed_at,
		expires_at = excluded.expires_at, sent = excluded.sent`,
		id, r.area, r.path, r.owner, r.state, r.inode, r.size, r.modifiedAt, r.changedAt.UnixNano(), completed, expires,
		r.sent)
	return err
}

func (s *store) forget(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM files WHERE id = ?", id)
	return err
}

func (s *store) setBrowserUser(ctx context.Context, name string) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO browser_user (id, name) VALUES (1, ?)
		ON CONFLICT (id) DO UPDATE SET name = excluded.name WHERE name <> excluded.name`, name)
	return err
}

// browserUser returns an empty name if nobody has used the remote browser yet.
func (s *store) browserUser(ctx context.Context) (string, error) {
	var name string
	err := s.db.QueryRowContext(ctx, "SELECT name FROM browser_user").Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return name, err
}
