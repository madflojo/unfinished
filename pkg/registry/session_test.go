//go:build linux || darwin

package registry

import (
	"encoding/base32"
	"errors"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
)

func TestSessionID(t *testing.T) {
	path := filepath.Join(privateDir(t), "sessions.db")
	seen := map[string]bool{}
	var first string
	for _, tc := range []struct {
		name, platform, native string
		reuse                  bool
	}{
		{"first", "A", "abc", false},
		{"same pair", "A", "abc", true},
		{"another platform", "B", "abc", false},
		{"another native ID", "A", "ABC", false},
		{"platform only", "A", "", false},
		{"same platform only", "A", "", false},
		{"anonymous", "", "", false},
		{"another anonymous", "", "", false},
		{"original pair", "A", "abc", true},
	} {
		t.Log(tc.name)
		id := commitSession(t, path, tc.platform, tc.native)
		raw, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(id)
		if err != nil || len(raw) != 16 || uuid.UUID(raw).Version() != 4 || uuid.UUID(raw).Variant() != uuid.RFC4122 {
			t.Fatalf("invalid ID %q", id)
		}
		if tc.reuse && id != first || !tc.reuse && seen[id] {
			t.Fatalf("unexpected mapping %q, original %q", id, first)
		}
		if first == "" {
			first = id
		}
		seen[id] = true
	}
}

func commitSession(t *testing.T, path, p, n string) string {
	t.Helper()

	s, err := Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	tx, err := s.db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()

	id, err := sessionID(t.Context(), tx, p, n)
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	var platform, native string
	if err := s.db.QueryRow("SELECT platform, coalesce(native,'') FROM sessions WHERE id=?", id).Scan(&platform, &native); err != nil || platform != p || native != n {
		t.Fatalf("stored (%q,%q): %v", platform, native, err)
	}
	return id
}

func TestSessionRollback(t *testing.T) {
	path := filepath.Join(privateDir(t), "rollback.db")
	s, err := Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	tx, err := s.db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()

	if id, err := sessionID(t.Context(), tx, "", "abc"); id != "" || !errors.Is(err, errMissingPlatform) {
		t.Fatalf("native only: %q %v", id, err)
	}
	if _, err := sessionID(t.Context(), tx, "A", "abc"); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := tx.QueryRow("SELECT count(*) FROM sessions").Scan(&n); err != nil || n != 1 {
		t.Fatalf("before rollback: %d rows, %v", n, err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRow("SELECT count(*) FROM sessions").Scan(&n); err != nil || n != 0 {
		t.Fatalf("after rollback: %d rows, %v", n, err)
	}
}
