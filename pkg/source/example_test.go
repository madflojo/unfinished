package source_test

import (
	"context"
	"fmt"

	"github.com/madflojo/unfinished/pkg/source"
)

// restrictedReader recognizes one item but cannot access its contents.
type restrictedReader struct{ target source.Ref }

func (r restrictedReader) Read(ctx context.Context, ref source.Ref) (source.Result, error) {
	if err := ctx.Err(); err != nil {
		return source.Result{}, err
	}
	if ref != r.target {
		return source.Result{}, source.ErrInvalidRef
	}

	return source.Result{
		Ref:  ref,
		Gaps: []source.Gap{{Signal: "item", Code: "denied", Affected: 1}},
	}, nil
}

func ExampleReader() {
	ref := source.Ref{Provider: "github", Host: "github.com", Kind: "pull_request", Key: "example/lib#42"}
	var reader source.Reader = restrictedReader{target: ref}

	result, err := reader.Read(context.Background(), ref)
	if err != nil {
		fmt.Println(err)
		return
	}

	for _, gap := range result.Gaps {
		fmt.Println(result.Ref.Key, gap.Signal, gap.Code)
	}
	// Output: example/lib#42 item denied
}
