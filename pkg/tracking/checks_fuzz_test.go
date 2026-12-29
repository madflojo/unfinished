package tracking

import "testing"

func FuzzCheckIdentity(f *testing.F) {
	f.Add("test", "abc")
	f.Add("", "abc")
	f.Add("test", "def")
	f.Fuzz(func(t *testing.T, logicalID, revision string) {
		failed, pass := attempts()
		pass.LogicalID = logicalID
		pass.Key.Revision = revision

		history := make(checkFailures)
		history.observe(observation(failed, pass))
		want := logicalID == failed.LogicalID && revision == failed.Key.Revision
		if got, ok := history[failed.Key]; !ok || got.resolved != want {
			t.Fatalf("failure = %+v, want resolved %v", got, want)
		}
	})
}
