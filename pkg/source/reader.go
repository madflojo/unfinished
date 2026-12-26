// Package source defines the work item contract shared by readers and their callers.
// Provider packages construct readers and translate their responses into these types.
package source

import (
	"context"
	"errors"
	"time"
)

// ErrInvalidRef identifies a malformed reference or one outside the reader’s
// configured provider, host or kind. Readers reject it before making a request.
var ErrInvalidRef = errors.New("invalid work item reference")

// Ref identifies a work item. All fields are required. Host includes the port
// when configured. Key is canonical within the provider, host and kind. Never
// include credentials or session identifiers.
type Ref struct {
	Provider string
	Host     string
	Kind     string
	Key      string
}

// Gap describes missing evidence for one signal. Code is a stable failure code.
// Affected counts distinct resources, counting an unreadable collection once
// when its size is unknown. RetryAt is a UTC time when known, otherwise nil.
type Gap struct {
	Signal   string
	Code     string
	Affected int
	RetryAt  *time.Time
}

// Result holds caller-owned data, including nested slices and pointers.
// Check identity and coverage before use. The zero value is invalid on success.
//
// With an item, account for each expected signal exactly once in Verified,
// Inapplicable or Gaps. Sort each list by signal name. Gaps make a read partial
// even when some facts are available. Only complete reads advance the baseline.
//
// An unavailable read has a nil Item, one "item" gap and no evidence or other
// coverage. It cannot erase previously verified facts.
type Result struct {
	Ref          Ref
	Item         *WorkItem
	Evidence     Evidence
	Verified     []string
	Inapplicable []string
	Gaps         []Gap
}

// WorkItem pairs an opaque ID scoped to the provider and host with a lifecycle
// state. An unknown state requires a lifecycle gap.
type WorkItem struct {
	ID    string
	State string
}

// Reader retrieves one work item per call. Implementations must support concurrent
// calls and honor context cancellation and deadlines throughout the read.
//
// Read echoes ref on success, including partial and unavailable reads. A failed
// build is evidence. A remote timeout while ctx is active is a gap. For invalid
// references, context errors or local failures, return a zero Result and an error
// that preserves its cause for errors.Is.
type Reader interface {
	Read(ctx context.Context, ref Ref) (Result, error)
}
