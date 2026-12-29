//go:build linux || darwin

package registry

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/madflojo/unfinished/pkg/source"
)

func firstFailure(t *testing.T, s *Store) refresh {
	t.Helper()
	ref := source.Ref{Provider: "github", Host: "github.com", Kind: "pull_request", Key: "org/repo#7"}
	saved, err := s.register(t.Context(), registration{ref: ref})
	if err != nil {
		t.Fatal(err)
	}

	b := source.Build{
		Key:       source.BuildKey{System: "github", Kind: "check", ID: "run1", Revision: "abc", Target: "head"},
		LogicalID: "lint", Status: "completed", Conclusion: "failed",
	}
	return refresh{
		item: saved.item,
		result: source.Result{
			Ref: ref, Item: &source.WorkItem{ID: "PR7", State: "open"},
			Verified: []string{"checks", "lifecycle"},
			Evidence: source.Evidence{Builds: []source.Build{b}},
		},
		failures: []source.Build{b},
	}
}

func commitRefresh(t *testing.T, s *Store, r refresh) []string {
	t.Helper()
	tx, err := s.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	ids, err := saveRefresh(t.Context(), tx, r)
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	return ids
}

func TestRefreshCrash(t *testing.T) {
	ctx := t.Context()
	if args := os.Args; len(args) == 4 && args[2] == "--" {
		path := args[3]
		s, err := Open(ctx, path)
		if err != nil {
			t.Fatal(err)
		}
		r := firstFailure(t, s)
		tx, err := s.db.Begin()
		if err != nil {
			t.Fatal(err)
		}
		ids, err := saveRefresh(ctx, tx, r)
		if err != nil || len(ids) != 1 || ids[0] == "" {
			t.Fatalf("save: %v %v", ids, err)
		}

		// Private test oracle. No production caller sees the ID before commit.
		if err := os.WriteFile(path+".expected", []byte(r.item+" "+ids[0]), 0600); err != nil {
			t.Fatal(err)
		}
		if filepath.Base(path) == "after" {
			if err := tx.Commit(); err != nil {
				t.Fatal(err)
			}
		}
		if err := syscall.Kill(os.Getpid(), syscall.SIGKILL); err != nil {
			t.Fatal(err)
		}
		return
	}

	for _, phase := range []string{"before", "after"} {
		path := filepath.Join(privateDir(t), phase)
		runWriter(t, path)
		expected, err := os.ReadFile(path + ".expected")
		if err != nil {
			t.Fatal(err)
		}
		s, err := Open(ctx, path)
		if err != nil {
			t.Fatal(err)
		}
		item, expected, ok := bytes.Cut(expected, []byte(" "))
		var registered string
		if err := s.db.QueryRow("SELECT id FROM registrations").Scan(&registered); err != nil || !ok || registered != string(item) {
			t.Fatalf("registration after %s: %s, want %s (%v)", phase, registered, item, err)
		}

		r := firstFailure(t, s)
		if phase == "before" {
			var n int
			if err := s.db.QueryRow("SELECT (SELECT count(*) FROM observations)+(SELECT count(*) FROM failures)").Scan(&n); err != nil || n != 0 {
				t.Fatalf("before: %d rows, %v", n, err)
			}
			expected = []byte(commitRefresh(t, s, r)[0])
		}
		checkSaved(t, s, r, string(expected), nil, nil)

		// A new comparison of unchanged evidence emits no additional change.
		retry := r
		retry.revision = 1
		retry.failures = nil
		if ids := commitRefresh(t, s, retry); len(ids) != 0 {
			t.Fatal(ids)
		}
		checkSaved(t, s, r, string(expected), nil, nil)
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

func checkSaved(t *testing.T, s *Store, r refresh, id string, partial *source.Result, resolution *source.Build) {
	t.Helper()
	var count, pending int
	err := s.db.QueryRow("SELECT count(*),count(*) FILTER (WHERE resolution IS NULL) FROM failures").Scan(&count, &pending)
	if err != nil || count != 1 || (pending == 1) != (resolution == nil) {
		t.Fatalf("total %d pending %d: %v", count, pending, err)
	}

	var baseline, attempt, build, pass []byte
	err = s.db.QueryRow(`SELECT baseline,partial,evidence,resolution FROM observations JOIN failures USING(item) WHERE item=? AND id=?`, r.item, id).Scan(&baseline, &attempt, &build, &pass)
	if err != nil {
		t.Fatal(err)
	}
	compare := func(got []byte, want any) {
		t.Helper()
		data, err := json.Marshal(want)
		if err != nil {
			t.Fatal(err)
		}
		if string(data) == "null" {
			data = nil
		}
		if !bytes.Equal(got, data) {
			t.Fatalf("got %s, want %s", got, data)
		}
	}
	compare(baseline, r.result)
	compare(attempt, partial)
	compare(build, r.failures[0])
	compare(pass, resolution)
}

func TestRefresh(t *testing.T) {
	s, err := Open(t.Context(), filepath.Join(privateDir(t), "registry.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()

	r := firstFailure(t, s)
	id := commitRefresh(t, s, r)[0]

	partial := refresh{item: r.item, revision: 1, result: source.Result{Ref: r.result.Ref, Gaps: []source.Gap{{Signal: "item", Code: "timeout", Affected: 1}}}}
	if ids := commitRefresh(t, s, partial); len(ids) > 0 {
		t.Fatal(ids)
	}
	checkSaved(t, s, r, id, &partial.result, nil)

	for _, tc := range []struct {
		name string
		edit func(*refresh)
		want error
	}{
		{"stale", func(v *refresh) { v.revision = 0 }, errStaleRefresh},
		{"delayed partial", func(v *refresh) {
			*v = partial
			v.result.Gaps = []source.Gap{{Signal: "item", Code: "denied", Affected: 1}}
		}, errStaleRefresh},
		{"wrong ref", func(v *refresh) { v.result.Ref.Key = "other" }, source.ErrInvalidRef},
		{"wrong resource", func(v *refresh) { v.result.Item = &source.WorkItem{ID: "other"} }, source.ErrInvalidRef},
		{"partial with changes", func(v *refresh) { v.result = partial.result }, errInvalidRefresh},
		{"unknown resolution", func(v *refresh) {
			v.failures = nil
			v.resolutions = map[source.BuildKey]source.Build{{ID: "wrong"}: {}}
		}, errStaleRefresh},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := r
			v.revision = 2
			tc.edit(&v)

			tx, err := s.db.Begin()
			if err != nil {
				t.Fatal(err)
			}
			ids, err := saveRefresh(t.Context(), tx, v)

			if e := tx.Rollback(); e != nil {
				t.Fatal(e)
			}
			if !errors.Is(err, tc.want) || len(ids) != 0 {
				t.Fatalf("got %v %v", ids, err)
			}
			checkSaved(t, s, r, id, &partial.result, nil)
		})
	}

	pass := passingRerun(r.failures[0])
	r.result.Evidence.Builds = []source.Build{pass}
	commitRefresh(t, s, refresh{item: r.item, revision: 2, result: r.result, resolutions: map[source.BuildKey]source.Build{r.failures[0].Key: pass}})
	checkSaved(t, s, r, id, nil, &pass)
}

func TestFirstPartial(t *testing.T) {
	s, err := Open(t.Context(), filepath.Join(privateDir(t), "registry.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()

	r := firstFailure(t, s)
	partial := r.result
	partial.Gaps = []source.Gap{{Signal: "reviews", Code: "denied", Affected: 1}}
	if ids := commitRefresh(t, s, refresh{item: r.item, result: partial}); len(ids) != 0 {
		t.Fatal(ids)
	}

	var attempt []byte
	err = s.db.QueryRow("SELECT partial FROM observations WHERE item=? AND revision=1 AND baseline IS NULL AND NOT EXISTS(SELECT 1 FROM failures)", r.item).Scan(&attempt)
	want, e := json.Marshal(partial)
	if err != nil || e != nil || !bytes.Equal(attempt, want) {
		t.Fatalf("first partial: %s %v %v", attempt, err, e)
	}

	r.revision = 1
	id := commitRefresh(t, s, r)[0]
	checkSaved(t, s, r, id, nil, nil)
}

func passingRerun(failed source.Build) source.Build {
	pass := failed
	pass.Supersedes = []source.BuildKey{pass.Key}
	pass.Key.ID = "run2"
	pass.Conclusion = "passed"
	return pass
}

func TestSameObservationRerun(t *testing.T) {
	path := filepath.Join(privateDir(t), "registry.db")
	s, err := Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	r := firstFailure(t, s)
	failed := r.failures[0]
	pass := passingRerun(failed)
	r.result.Evidence.Builds = []source.Build{pass, failed}
	r.resolutions = map[source.BuildKey]source.Build{failed.Key: pass}

	id := commitRefresh(t, s, r)[0]
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()

	checkSaved(t, s, r, id, nil, &pass)
	replay := refresh{item: r.item, revision: 1, result: r.result}
	if ids := commitRefresh(t, s, replay); len(ids) != 0 {
		t.Fatal(ids)
	}
	checkSaved(t, s, r, id, nil, &pass)
}
