//go:build linux || darwin

package registry

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestOpen(t *testing.T) {
	path := filepath.Join(privateDir(t), "custom ?#% file.db")
	first, err := Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	id := first.id
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}

	second, err := Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = second.Close() }()
	if id == "" || second.id != id {
		t.Fatalf("registry identity %q became %q", id, second.id)
	}
}

func TestReject(t *testing.T) {
	for _, tc := range []struct {
		name, setup string
		want        error
	}{
		{"foreign database", "CREATE TABLE other(value)", ErrIncompatible},
		{"missing identity", "DELETE FROM registry", ErrIncompatible},
		{"persistent WAL", "PRAGMA journal_mode=WAL", ErrIncompatible},
		{"wrong application", "PRAGMA application_id=1", ErrIncompatible},
		{"damaged identity page", "damage", ErrIncompatible},
		{"future version", "PRAGMA user_version=5", ErrIncompatible},
		{"previous prototype", "DROP TABLE failures; DROP TABLE observations; PRAGMA user_version=3", ErrIncompatible},
		{"missing observations", "DROP TABLE observations", ErrIncompatible},
		{"missing failures", "DROP TABLE failures", ErrIncompatible},
		{"missing registrations", "DROP TABLE registrations", ErrIncompatible},
		{"missing sessions", "DROP TABLE sessions", ErrIncompatible},
		{"empty", "", ErrIncompatible},
		{"corrupt", "garbage", ErrIncompatible},
		{"public database", "public", ErrUnsafePath},
		{"symlink", "link", ErrUnsafePath},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(privateDir(t), "store.db")
			switch tc.setup {
			case "", "garbage", "public", "link":
				if err := os.WriteFile(path, []byte(tc.setup), 0600); err != nil {
					t.Fatal(err)
				}
				if tc.setup == "public" {
					if err := os.Chmod(path, 0644); err != nil {
						t.Fatal(err)
					}
				}
				if tc.setup == "link" {
					if err := os.Symlink(path, path+".link"); err != nil {
						t.Fatal(err)
					}
					path += ".link"
				}
			default:
				s, err := Open(t.Context(), path)
				if err != nil {
					t.Fatal(err)
				}
				if tc.setup == "damage" {
					var page, size int
					if err := s.db.QueryRow("SELECT rootpage, page_size FROM sqlite_schema, pragma_page_size WHERE name='registry'").Scan(&page, &size); err != nil {
						t.Fatal(err)
					}
					if err := s.Close(); err != nil {
						t.Fatal(err)
					}
					data, err := os.ReadFile(path)
					if err != nil {
						t.Fatal(err)
					}
					data[(page-1)*size] = 0xff
					if err := os.WriteFile(path, data, 0600); err != nil {
						t.Fatal(err)
					}
					break
				}
				if _, err := s.db.Exec(tc.setup); err != nil {
					t.Fatal(err)
				}
				if err := s.Close(); err != nil {
					t.Fatal(err)
				}
			}
			before, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if s, err := Open(t.Context(), path); s != nil || !errors.Is(err, tc.want) {
				t.Fatalf("Open = %v, %v, want nil, %v", s, err, tc.want)
			}
			after, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(before, after) {
				t.Fatalf("file changed or unreadable: %v", err)
			}
		})
	}
}

// Stop the writer without rolling back or closing SQLite. The parent checks
// the same files again after the kernel releases the process locks.
func TestPrivateJournal(t *testing.T) {
	if args := os.Args; len(args) == 4 && args[2] == "--" {
		path := args[3]
		syscall.Umask(0)
		s, err := Open(t.Context(), path)
		if err != nil {
			t.Fatal(err)
		}
		tx, err := s.db.Begin()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec("UPDATE registry SET id = 'unfinished'"); err != nil {
			t.Fatal(err)
		}
		checkFiles(t, path)
		if err := os.WriteFile(path+".expected", []byte(s.id), 0600); err != nil {
			t.Fatal(err)
		}
		if err := syscall.Kill(os.Getpid(), syscall.SIGKILL); err != nil {
			t.Fatal(err)
		}
		return
	}
	path := filepath.Join(privateDir(t), "custom.db")
	runWriter(t, path)
	checkFiles(t, path)
	s, err := Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	expected, err := os.ReadFile(path + ".expected")
	if err != nil || s.id != string(expected) {
		t.Fatalf("lost original identity: got %q want %q (%v)", s.id, expected, err)
	}
}

func checkFiles(t *testing.T, path string) {
	t.Helper()
	for _, name := range []string{path, path + "-journal"} {
		info, err := os.Stat(name)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0600 {
			t.Fatalf("%s mode %o", name, info.Mode().Perm())
		}
	}
}

func privateDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestOrphanJournal(t *testing.T) {
	path := filepath.Join(privateDir(t), "custom.db")
	if err := os.WriteFile(path+"-journal", []byte("existing"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(t.Context(), path); !errors.Is(err, ErrIncompatible) {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected database: %v", err)
	}
}

func TestConcurrentOpen(t *testing.T) {
	path := filepath.Join(privateDir(t), "new.db")
	ids := make(chan string, 4)
	for range cap(ids) {
		go func() {
			s, err := Open(t.Context(), path)
			if err != nil {
				t.Error(err)
				ids <- ""
				return
			}
			if err := s.Close(); err != nil {
				t.Error(err)
			}
			ids <- s.id
		}()
	}
	first := <-ids
	for i := 1; i < cap(ids); i++ {
		if id := <-ids; id != first || id == "" {
			t.Errorf("inconsistent IDs %q and %q", first, id)
		}
	}
}

func TestOpenGuards(t *testing.T) {
	dir := privateDir(t)
	path := filepath.Join(dir, "store.db")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Open(ctx, path); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled Open: %v", err)
	}

	if err := os.Chmod(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(t.Context(), path); !errors.Is(err, ErrUnsafePath) {
		t.Fatalf("shared directory: %v", err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected database: %v", err)
	}
}

// A spilled rollback journal can cause writes even on SQLite's first SELECT.
func TestForeignRecovery(t *testing.T) {
	if args := os.Args; len(args) == 4 && args[2] == "--" {
		db, err := connect(args[3])
		if err != nil {
			t.Fatal(err)
		}
		_, err = db.Exec("CREATE TABLE other (v BLOB); INSERT INTO other VALUES(zeroblob(100000)); PRAGMA cache_size=2; BEGIN IMMEDIATE; UPDATE other SET v=randomblob(100000)")
		if err != nil {
			t.Fatal(err)
		}
		if err := syscall.Kill(os.Getpid(), syscall.SIGKILL); err != nil {
			t.Fatal(err)
		}
		return
	}
	path := filepath.Join(privateDir(t), "foreign.db")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	runWriter(t, path)
	read := func(name string) []byte {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	db, journal := read(path), read(path+"-journal")
	if !bytes.HasPrefix(journal, []byte{0xd9, 0xd5, 0x05, 0xf9, 0x20, 0xa1, 0x63, 0xd7}) {
		t.Fatal("expected a hot journal")
	}
	if _, err := Open(t.Context(), path); !errors.Is(err, ErrIncompatible) {
		t.Fatalf("Open: %v", err)
	}
	after, aux := read(path), read(path+"-journal")
	if !bytes.Equal(db, after) || !bytes.Equal(journal, aux) {
		t.Fatal("modified foreign files")
	}
}

func runWriter(t *testing.T, path string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^"+t.Name()+"$", "--", path)

	output, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if ctx.Err() != nil || !errors.As(err, &exit) || exit.Sys().(syscall.WaitStatus).Signal() != syscall.SIGKILL {
		t.Fatalf("writer: %v %s", err, output)
	}
}
