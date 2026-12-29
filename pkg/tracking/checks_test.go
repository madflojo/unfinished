package tracking

import (
	"testing"

	"github.com/madflojo/unfinished/pkg/source"
)

func observation(builds ...source.Build) source.Result {
	return source.Result{Item: &source.WorkItem{ID: "42", State: "open"}, Verified: []string{"checks"}, Evidence: source.Evidence{Builds: builds}}
}

func attempts() (source.Build, source.Build) {
	key := source.BuildKey{System: "ci", Kind: "check", ID: "build", Revision: "abc", Target: "head", Attempt: 1}
	failed := source.Build{Key: key, LogicalID: "test", Status: "completed", Conclusion: "failed"}
	pass := failed
	pass.Key.ID = "rerun"
	pass.Key.Attempt++
	pass.Conclusion = "passed"
	pass.Supersedes = []source.BuildKey{key}

	return failed, pass
}

func TestCheckFailure(t *testing.T) {
	failed, pass := attempts()
	key := failed.Key
	for _, tc := range []struct {
		name     string
		change   func(*source.Build)
		resolves bool
	}{
		{"verified replacement", func(*source.Build) {}, true},
		{"missing link", func(b *source.Build) { b.Supersedes = nil }, false},
		{"different revision", func(b *source.Build) { b.Key.Revision = "def" }, false},
		{"different system", func(b *source.Build) { b.Key.System = "other" }, false},
		{"different target", func(b *source.Build) { b.Key.Target = "group" }, false},
		{"different kind", func(b *source.Build) { b.Key.Kind = "job" }, false},
		{"different logical check", func(b *source.Build) { b.LogicalID = "other" }, false},
		{"queued", func(b *source.Build) { b.Status = "queued"; b.Conclusion = "" }, false},
		{"wrong attempt", func(b *source.Build) { other := key; other.Attempt = 3; b.Supersedes = []source.BuildKey{other} }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			next := pass
			tc.change(&next)
			state := make(checkFailures)
			state.observe(observation(failed))
			state.observe(observation(failed))
			if f, ok := state[key]; !ok || len(state) != 1 || !f.pending() {
				t.Fatal("expected one pending baseline failure")
			}

			state.observe(observation(next))
			if state[key].resolved != tc.resolves || state[key].pending() == tc.resolves {
				t.Fatalf("failure after rerun: %+v", state[key])
			}
		})
	}
}

func TestRecovery(t *testing.T) {
	failed, pass := attempts()
	history := make(checkFailures)
	history.observe(observation(failed))

	partial := observation(pass)
	partial.Gaps = []source.Gap{{Signal: "reviews", Code: "denied", Affected: 1}}
	for _, missing := range []source.Result{{}, observation(), partial} {
		history.observe(missing)
		if f, ok := history[failed.Key]; !ok || !f.pending() {
			t.Fatal("missing evidence cleared failure")
		}
	}

	history.observe(observation(pass))
	history.observe(observation(failed))
	if f := history[failed.Key]; !f.resolved || f.accepted || f.replacement != pass.Key {
		t.Fatalf("replayed failure: %+v", f)
	}

	again := failed
	again.Key.Attempt = 3
	history.observe(observation(again))
	if f, ok := history[again.Key]; !ok || !f.pending() || len(history) != 2 {
		t.Fatal("expected a new pending occurrence")
	}
}

func TestCheckOrder(t *testing.T) {
	failed, pass := attempts()
	history := make(checkFailures)
	history.observe(observation(pass, failed))
	if !history[failed.Key].resolved {
		t.Fatal("missed successor before failure")
	}

	history[failed.Key] = checkFailure{logicalID: failed.LogicalID, accepted: true}
	history.observe(observation(failed))
	if f := history[failed.Key]; !f.accepted || f.resolved || f.pending() {
		t.Fatalf("replay changed accepted failure: %+v", f)
	}

	history.observe(observation(failed, pass))
	if f := history[failed.Key]; !f.accepted || !f.resolved {
		t.Fatalf("lost acceptance or recovery: %+v", f)
	}
}
