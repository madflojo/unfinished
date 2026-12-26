package mock_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/madflojo/unfinished/pkg/source"
	"github.com/madflojo/unfinished/pkg/source/mock"
)

func TestReader(t *testing.T) {
	// This test provider reports only lifecycle and reviews.
	ref := source.Ref{Provider: "fixture", Host: "example.org", Kind: "change", Key: "42"}
	item := source.WorkItem{ID: "42", State: "open"}

	for _, tc := range []struct {
		name   string
		result source.Result
		err    error
	}{
		{"complete", source.Result{Ref: ref, Item: &item, Verified: []string{"lifecycle", "reviews"}}, nil},
		{"partial", source.Result{Ref: ref, Item: &item, Verified: []string{"lifecycle"}, Gaps: []source.Gap{{Signal: "reviews", Code: "denied", Affected: 1}}}, nil},
		{"invalid reference", source.Result{}, fmt.Errorf("fixture: %w", source.ErrInvalidRef)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			calls := 0
			var reader source.Reader = mock.Reader{ReadFunc: func(c context.Context, r source.Ref) (source.Result, error) {
				calls++
				if c != ctx || r != ref {
					t.Fatalf("expected original context and reference, got %v and %+v", c, r)
				}
				return tc.result, tc.err
			}}

			got, err := reader.Read(ctx, ref)
			if calls != 1 || err != tc.err || !reflect.DeepEqual(got, tc.result) {
				t.Fatalf("Read called %d times, got (%+v, %v), want one call returning (%+v, %v)", calls, got, err, tc.result, tc.err)
			}
		})
	}
}

func TestReaderBeforeCallback(t *testing.T) {
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	unexpected := mock.Reader{ReadFunc: func(context.Context, source.Ref) (source.Result, error) {
		t.Error("called ReadFunc after cancellation")
		return source.Result{}, nil
	}}

	for _, tc := range []struct {
		name   string
		ctx    context.Context
		reader mock.Reader
		want   error
	}{
		{"missing function", t.Context(), mock.Reader{}, mock.ErrMissingReadFunc},
		{"cancelled", cancelled, unexpected, context.Canceled},
		{"cancelled before configuration check", cancelled, mock.Reader{}, context.Canceled},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.reader.Read(tc.ctx, source.Ref{})
			if !errors.Is(err, tc.want) || !reflect.DeepEqual(got, source.Result{}) {
				t.Fatalf("Read = (%+v, %v), want zero result and %v", got, err, tc.want)
			}
		})
	}
}
