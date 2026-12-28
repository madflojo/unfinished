//go:build linux || darwin

package registry_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/madflojo/unfinished/pkg/registry"
)

func ExampleOpen() {
	dir, err := os.MkdirTemp("", "unfinished-")
	if err != nil {
		panic(err)
	}
	defer func() { _ = os.RemoveAll(dir) }()

	store, err := registry.Open(context.Background(), filepath.Join(dir, "registry.db"))
	if err != nil {
		panic(err)
	}
	if err := store.Close(); err != nil {
		panic(err)
	}

	fmt.Println("Registry opened and closed")
	// Output: Registry opened and closed
}
