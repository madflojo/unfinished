// Package tracking compares verified observations of registered work items.
package tracking

import (
	"slices"

	"github.com/madflojo/unfinished/pkg/source"
)

// checkFailures indexes one item's failure history during comparison.
// Initialize it from saved occurrences, including resolved ones, so a replay
// cannot reopen a failure. The map belongs to this comparison only.
type checkFailures map[source.BuildKey]checkFailure

type checkFailure struct {
	logicalID   string
	accepted    bool
	resolved    bool
	replacement source.BuildKey
}

func (f checkFailure) pending() bool { return !f.accepted && !f.resolved }

// observe applies checks from one item after identity, coverage and link
// validation. Even a verified pass in a partial result must wait. Record
// failures first because the provider can return a rerun before its predecessor.
func (history checkFailures) observe(result source.Result) {
	if result.Item == nil || len(result.Gaps) > 0 || !slices.Contains(result.Verified, "checks") {
		return
	}

	for _, b := range result.Evidence.Builds {
		if b.Key.Kind != "check" || b.Status != "completed" || b.Conclusion != "failed" {
			continue
		}
		if _, seen := history[b.Key]; !seen {
			history[b.Key] = checkFailure{logicalID: b.LogicalID}
		}
	}

	for _, b := range result.Evidence.Builds {
		if b.Key.Kind == "check" && b.Status == "completed" && b.Conclusion == "passed" && b.LogicalID != "" {
			history.resolveDirect(b)
		}
	}
}

// resolveDirect requires an explicit replacement for the exact execution.
// Neither a name match nor a higher attempt number establishes succession.
func (history checkFailures) resolveDirect(b source.Build) {
	key := b.Key
	for _, prior := range b.Supersedes {
		f, ok := history[prior]
		if !ok || f.resolved || prior == key || f.logicalID != b.LogicalID {
			continue
		}
		if prior.System != key.System || prior.Kind != key.Kind ||
			prior.Target != key.Target || prior.Revision != key.Revision {
			continue
		}

		f.resolved = true
		f.replacement = key
		history[prior] = f
	}
}
