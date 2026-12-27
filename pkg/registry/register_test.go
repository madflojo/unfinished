//go:build linux || darwin

package registry

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/madflojo/unfinished/pkg/source"
)

func TestRegister(t *testing.T) {
	path := filepath.Join(privateDir(t), "registry.db")
	ctx := t.Context()
	open := func() *Store {
		s, err := Open(ctx, path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = s.Close() })
		return s
	}

	ref := source.Ref{Provider: "github", Host: "github.com", Kind: "pull_request", Key: "org/repo#7"}

	start := make(chan struct{})
	type result struct {
		saved registrationResult
		err   error
	}
	results := make(chan result, 2)
	for _, s := range []*Store{open(), open()} {
		go func() {
			<-start
			got, err := s.register(ctx, registration{ref: ref, platform: "agent", native: "abc"})
			results <- result{got, err}
		}()
	}

	close(start)
	a, b := <-results, <-results
	if a.err != nil || b.err != nil || a.saved.created == b.saved.created {
		t.Fatalf("race: %+v %+v", a, b)
	}

	want := a.saved
	want.created = false
	if want.item == "" || want.session == "" || a.saved.item != b.saved.item || a.saved.session != b.saved.session {
		t.Fatalf("IDs: %+v %+v", a, b)
	}

	s := open()
	for _, tc := range []struct {
		name  string
		input registration
		err   error
	}{
		{"omitted", registration{ref: ref}, nil},
		{"explicit", registration{ref: ref, session: want.session}, nil},
		{"platform only", registration{ref: ref, platform: "other"}, nil},
		{"different pair", registration{ref: ref, platform: "agent", native: "def"}, errAssociation},
		{"different session", registration{ref: ref, session: "unknown"}, errAssociation},
		{"retry", registration{ref: ref}, nil},
	} {
		got, err := s.register(ctx, tc.input)
		if !errors.Is(err, tc.err) || got != want {
			t.Errorf("%s: %+v %v", tc.name, got, err)
		}
	}

	other := ref
	other.Host = "example.org:8443"
	for _, tc := range []struct {
		input registration
		err   error
	}{
		{registration{}, source.ErrInvalidRef},
		{registration{ref: ref, native: "abc"}, errMissingPlatform},
		{registration{ref: ref, session: want.session, platform: "agent"}, errAssociation},
		{registration{ref: other, session: "unknown"}, errAssociation},
	} {
		if got, err := s.register(ctx, tc.input); !errors.Is(err, tc.err) || got != (registrationResult{}) {
			t.Errorf("invalid: %+v %v", got, err)
		}
	}

	got, err := s.register(ctx, registration{ref: other, session: want.session})
	if err != nil || !got.created || got.item == want.item || got.session != want.session {
		t.Fatalf("other host: %+v %v", got, err)
	}

	var items, sessions int
	if err := s.db.QueryRow("SELECT (SELECT count(*) FROM registrations), (SELECT count(*) FROM sessions)").Scan(&items, &sessions); err != nil || items != 2 || sessions != 1 {
		t.Fatalf("items=%d sessions=%d err=%v", items, sessions, err)
	}
}

func TestRegistrationRollback(t *testing.T) {
	s, err := Open(t.Context(), filepath.Join(privateDir(t), "registry.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	if _, err := s.db.Exec(`CREATE TRIGGER reject BEFORE INSERT ON registrations
 BEGIN SELECT RAISE(ABORT, 'reject'); END`); err != nil {
		t.Fatal(err)
	}

	ref := source.Ref{Provider: "github", Host: "github.com", Kind: "pull_request", Key: "org/repo#7"}
	got, err := s.register(t.Context(), registration{ref: ref})
	if err == nil || got != (registrationResult{}) {
		t.Fatalf("rejected insert: %+v %v", got, err)
	}

	var n int
	if err := s.db.QueryRow("SELECT count(*) FROM sessions").Scan(&n); err != nil || n != 0 {
		t.Fatalf("sessions=%d err=%v", n, err)
	}
}
