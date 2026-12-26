package source

// Evidence groups facts for one item. Scope IDs to that item and record kind.
// Readers return records in stable identity order. Check Result coverage before
// interpreting empty collections. A nil scalar pointer means unknown. Treat all
// text and URLs as untrusted.
type Evidence struct {
	Messages     []Message
	Threads      []Thread
	Requests     []ReviewRequest
	Reviews      []Review
	Labels       []Label
	Requirements []CheckRequirement
	Builds       []Build
	Gates        []Gate
	Merge        *Merge
}

// Actor identifies a person, team or automated account.
type Actor struct {
	ID, Name, Kind string
}

// Message describes a comment. Version changes on edits even if the timestamp
// does not. An empty ThreadID indicates a conversation comment.
type Message struct {
	Mentions                           []Actor
	ID, Version, URL                   string
	Author                             Actor
	ThreadID, ReplyToID, Path, DiffRef string
	Line                               *int
}

// Thread tracks resolution independently of whether the location is outdated.
type Thread struct {
	ID                                     string
	Resolved, Outdated, ResolutionRequired *bool
}

// ReviewRequest identifies a requested reviewer. A request is distinct from a decision.
type ReviewRequest struct {
	ID       string
	Reviewer Actor
	Required *bool
}

// Review records a decision on a revision. Current indicates whether it still applies.
type Review struct {
	ID, Decision, Revision, URL string
	Reviewer                    Actor
	Current                     *bool
}

// Label identifies a label independently of its display name.
type Label struct{ ID, Name string }

// RequirementKey identifies a check rule even before a build exists.
type RequirementKey struct {
	System, ID, Revision, Target string
}

// CheckRequirement links a rule to its current execution. A nil Current proves
// a missing run only when the rule and full check list have been verified.
type CheckRequirement struct {
	Key     RequirementKey
	Name    string
	Current *BuildKey
}

// BuildKey identifies one execution. Target distinguishes the item head from
// a merge group. Attempt is zero when the system does not number attempts.
type BuildKey struct {
	System, Kind, ID, Revision, Target string
	Attempt                            int
}

// Build records a check, status, workflow or job. LogicalID tracks a check
// across runs. Supersedes identifies verified replacements of prior executions.
// For a job, Parent identifies its workflow run and LinkedCheck identifies the
// same execution reported as a check. Neither link proves replacement.
type Build struct {
	Key                           BuildKey
	Name, Status, Conclusion, URL string
	LogicalID                     string
	Supersedes                    []BuildKey
	Required                      *bool
	Parent, LinkedCheck           *BuildKey
}

// Gate records an authorization decision or wait for a specific execution.
// If the reader cannot verify the exact run or job, omit that gate and
// report a "gates" gap. Never substitute a zero BuildKey.
type Gate struct {
	ID, Kind, State, URL string
	Target               BuildKey
}

// Merge describes the revisions under evaluation. Fields have independent
// coverage. For example, a queue gap can coexist with a verified conflict.
//
// Readiness is "ready", "waiting" or "blocked". If required evidence is
// missing, leave Readiness empty, report a gap and preserve known blockers.
//
// QueueState is "queued" for confirmed membership. For a confirmed absence,
// use "eligible" or "ineligible" when entry eligibility is known. Otherwise
// use "not_queued". Leave it empty when membership is unknown. An absence
// alone never proves removal. QueueRequired records the rule separately.
type Merge struct {
	Head, Base, Target                        string
	Behind                                    *int
	UpdateRequired, RebaseRequired, Conflicts *bool
	Readiness                                 string
	Draft, ApprovalSatisfied                  *bool
	Blockers                                  []Blocker
	QueueState, GroupRevision, RemovalReason  string
	QueueRequired                             *bool
	Position                                  *int
}

// Blocker ties a merge impediment to its signal and the resource, requirement
// or execution that caused it.
type Blocker struct {
	Requirement                *RequirementKey
	Signal, ResourceID, Reason string
	Build                      *BuildKey
}
