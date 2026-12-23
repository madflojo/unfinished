package imports_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"testing"
)

const module = "github.com/madflojo/unfinished"

type graph map[string][]string

// TestProductionImports reads the active build's imports without test dependencies.
func TestProductionImports(t *testing.T) {
	cmd := exec.CommandContext(t.Context(), "go", "list", "-json=ImportPath,Imports,Incomplete", "./...")
	cmd.Dir = "../.."
	var diag bytes.Buffer
	cmd.Stderr = &diag
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list: %v: %s", err, diag.String())
	}
	g, err := readGraph(bytes.NewReader(out))
	if err != nil {
		t.Fatal(err)
	}
	if err := g.check(); err != nil {
		t.Error(err)
	}
}

// readGraph keeps module-relative edges and rejects dangling references.
func readGraph(r io.Reader) (graph, error) {
	g := graph{}
	dec := json.NewDecoder(r)
	for {
		var pkg struct {
			ImportPath string
			Imports    []string
			Incomplete bool
		}
		err := dec.Decode(&pkg)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("decode go list: %w", err)
		}
		name, local := strings.CutPrefix(pkg.ImportPath, module+"/")
		if pkg.ImportPath == module {
			name = "."
		} else if !local {
			return nil, fmt.Errorf("unexpected package %q", pkg.ImportPath)
		}
		if name == "" || pkg.Incomplete {
			return nil, fmt.Errorf("incomplete package %q", pkg.ImportPath)
		}
		if _, exists := g[name]; exists {
			return nil, fmt.Errorf("duplicate package %q", name)
		}
		g[name] = nil
		for _, dep := range pkg.Imports {
			if dep == module {
				g[name] = append(g[name], ".")
			} else if local, ok := strings.CutPrefix(dep, module+"/"); ok {
				g[name] = append(g[name], local)
			}
		}
	}
	if _, ok := g["."]; !ok {
		return nil, fmt.Errorf("go list omitted %s", module)
	}
	for name, deps := range g {
		for _, dep := range deps {
			if _, ok := g[dep]; !ok {
				return nil, fmt.Errorf("go list omitted %s imported by %s", dep, name)
			}
		}
	}
	return g, nil
}

// check follows production edges from each guarded package as it lands.
func (g graph) check() error {
	for _, root := range []string{"pkg/tracking", "pkg/app", "pkg/source/github"} {
		queue := []string{root}
		paths := map[string]string{root: root}
		for len(queue) > 0 {
			name := queue[0]
			queue = queue[1:]
			for _, dep := range g[name] {
				if _, seen := paths[dep]; seen {
					continue
				}
				paths[dep] = paths[name] + " -> " + dep
				if forbidden(root, dep) {
					return fmt.Errorf("%s must not depend on %s: %s", root, dep, paths[dep])
				}
				queue = append(queue, dep)
			}
		}
	}
	return nil
}

func forbidden(root, dep string) bool {
	if root == "pkg/tracking" {
		return dep != "pkg/source"
	}
	for _, boundary := range []string{"pkg/registry", "pkg/cli", "pkg/tui"} {
		if dep == boundary || strings.HasPrefix(dep, boundary+"/") {
			return true
		}
	}
	if root == "pkg/app" {
		return strings.HasPrefix(dep, "pkg/source/")
	}
	return dep == "pkg/app" || strings.HasPrefix(dep, "pkg/app/")
}
