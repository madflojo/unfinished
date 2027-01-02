// Package registry opens experimental, local SQLite registries.
package registry

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// ErrIncompatible indicates an unrecognized or damaged registry.
var ErrIncompatible = errors.New("incompatible registry")

// ErrUnsafePath indicates that private access cannot be established.
var ErrUnsafePath = errors.New("unsafe registry path")

// Store owns the database connections for one registry.
type Store struct {
	db *sql.DB
	id string
}

// Open opens or creates a registry file in an existing private directory.
// The caller must control the directory and its ancestors throughout use.
// Use a local filesystem with exclusive rename and no inherited access grants.
// Keep the database and its own rollback journal together in this directory.
// Only Linux and macOS currently support these checks. The caller must close the store.
func Open(ctx context.Context, path string) (*Store, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if path == "" || strings.ContainsRune(path, 0) {
		return nil, ErrUnsafePath
	}
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if err := checkPrivate(filepath.Dir(path), true); err != nil {
		return nil, err
	}

	hasJournal := false
	for _, suffix := range []string{"-journal", "-wal", "-shm"} {
		if strings.HasSuffix(strings.ToLower(path), suffix) {
			return nil, ErrUnsafePath
		}
		err := checkPrivate(path+suffix, false)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		// This format uses the rollback journal. Never attach unrelated WAL files.
		if suffix != "-journal" {
			return nil, ErrIncompatible
		}
		hasJournal = true
	}
	if err := checkPrivate(path, false); errors.Is(err, os.ErrNotExist) {
		if hasJournal {
			return nil, ErrIncompatible
		}
		if err := initialize(ctx, path); err != nil && !errors.Is(err, os.ErrExist) {
			return nil, err
		}
		if err := checkPrivate(path, false); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}

	if err := preflight(ctx, path); err != nil {
		return nil, err
	}
	db, err := connect(path)
	if err != nil {
		return nil, err
	}
	s := &Store{db: db}
	if err := s.verify(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

// Close releases the registry after the caller finishes all operations.
func (s *Store) Close() error { return s.db.Close() }

// Take the write lock at BeginTx so concurrent registrations wait before
// reading. Bound lock contention on each pooled connection.
func connect(path string) (*sql.DB, error) {
	u := url.URL{Scheme: "file", Path: path, RawQuery: "mode=rw&_txlock=immediate&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)"}
	return sql.Open("sqlite", u.String())
}

const sessionSchema = `CREATE TABLE sessions (
 id TEXT PRIMARY KEY, platform TEXT NOT NULL, native TEXT,
 UNIQUE(platform, native)
) STRICT`

const schema = "CREATE TABLE registry (id TEXT PRIMARY KEY) STRICT"

// Publish a complete database without replacing a concurrent creator's file.
// An interrupted initialization can leave a private temporary file.
func initialize(ctx context.Context, path string) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".unfinished-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	if err := f.Close(); err != nil {
		return err
	}
	db, err := connect(f.Name())
	if err != nil {
		return err
	}
	_, err = db.ExecContext(ctx, schema+"; "+sessionSchema+"; "+registrationSchema+"; "+observationSchema+"; "+failureSchema+"; PRAGMA application_id=0x554E4649; PRAGMA user_version=4; INSERT INTO registry VALUES (?)", rand.Text())
	if err := errors.Join(err, db.Close()); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return publish(f.Name(), path)
}

// SQLite can recover a hot journal on the first ordinary read. Inspect only
// fixed format metadata without recovery or locks. Verify again under SQLite's
// normal locking before trusting any registry contents.
func preflight(ctx context.Context, path string) error {
	u := url.URL{Scheme: "file", Path: path, RawQuery: "mode=ro&immutable=1"}
	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	return verifyFormat(ctx, db)
}

func readError(err error) error {
	var e *sqlite.Error
	if errors.As(err, &e) {
		switch e.Code() & 0xff {
		case sqlite3.SQLITE_NOTADB, sqlite3.SQLITE_CORRUPT:
			return fmt.Errorf("%w: %w", ErrIncompatible, err)
		}
	}
	return err
}

// Header bytes 18 and 19 (zero-based) must both specify rollback mode.
// PRAGMA journal_mode alone hides persistent WAL mode on immutable reads.
func verifyFormat(ctx context.Context, db *sql.DB) error {
	var valid bool
	err := db.QueryRowContext(ctx, `SELECT
 EXISTS (SELECT 1 FROM sqlite_dbpage WHERE pgno=1 AND substr(data,19,2)=x'0101') AND
 (SELECT application_id FROM pragma_application_id) = 0x554E4649 AND
 (SELECT user_version FROM pragma_user_version) = 4 AND
 (SELECT count(*) FROM sqlite_schema WHERE sql IS NOT NULL) = 5 AND
 EXISTS (SELECT 1 FROM sqlite_schema WHERE type='table' AND name='registry' AND sql=?) AND
 EXISTS (SELECT 1 FROM sqlite_schema WHERE type='table' AND name='sessions' AND sql=?) AND
 EXISTS (SELECT 1 FROM sqlite_schema WHERE type='table' AND name='registrations' AND sql=?) AND
 EXISTS (SELECT 1 FROM sqlite_schema WHERE type='table' AND name='observations' AND sql=?) AND
 EXISTS (SELECT 1 FROM sqlite_schema WHERE type='table' AND name='failures' AND sql=?)`, schema, sessionSchema, registrationSchema, observationSchema, failureSchema).Scan(&valid)
	if err != nil {
		return readError(err)
	}
	if !valid {
		return ErrIncompatible
	}
	return nil
}

func (s *Store) verify(ctx context.Context) error {
	if err := verifyFormat(ctx, s.db); err != nil {
		return err
	}
	var count int
	if err := s.db.QueryRowContext(ctx, "SELECT count(*), coalesce(min(id),'') FROM registry").Scan(&count, &s.id); err != nil {
		return readError(err)
	}
	if count != 1 || s.id == "" {
		return ErrIncompatible
	}
	return nil
}
