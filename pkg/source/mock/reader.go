// Package mock lets tests supply a work item reader without a live provider.
package mock

import (
	"context"
	"errors"

	"github.com/madflojo/unfinished/pkg/source"
)

// ErrMissingReadFunc indicates that the reader has no scripted behavior.
var ErrMissingReadFunc = errors.New("mock reader has no ReadFunc")

// Reader delegates each read to a caller-supplied function.
type Reader struct {
	// ReadFunc validates the reference, honors cancellation during the read
	// and returns a fresh result. Synchronize any state shared across calls.
	ReadFunc func(context.Context, source.Ref) (source.Result, error)
}

// Read checks the context before checking for a missing ReadFunc.
// Otherwise it passes the arguments and result through unchanged.
func (r Reader) Read(ctx context.Context, ref source.Ref) (source.Result, error) {
	if err := ctx.Err(); err != nil {
		return source.Result{}, err
	}
	if r.ReadFunc == nil {
		return source.Result{}, ErrMissingReadFunc
	}
	return r.ReadFunc(ctx, ref)
}
