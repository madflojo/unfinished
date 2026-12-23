// Package imports_test checks production dependencies within Unfinished.
package imports_test

import (
	"strings"
	"testing"
)

// TestRules checks both ends of each boundary and the path between them.
func TestRules(t *testing.T) {
	for _, tc := range []struct {
		from, via, to string
		violation     bool
	}{
		{"pkg/tracking", "", "pkg/source", false},
		{"pkg/tracking", "", "pkg/helper", true},
		{"pkg/tracking", "pkg/source", "pkg/source/github", true},
		{"pkg/app", "", "pkg/tracking", false},
		{"pkg/app", "", "pkg/registry", true},
		{"pkg/app", "", "pkg/registry/sqlite", true},
		{"pkg/app", "", "pkg/client", false},
		{"pkg/app", "pkg/helper", "pkg/source/github", true},
		{"pkg/app", "", "pkg/cli", true},
		{"pkg/app", "", "pkg/tui", true},
		{"pkg/source/github", "", "pkg/source", false},
		{"pkg/source/github", "", "pkg/app", true},
		{"pkg/source/github", "pkg/helper", "pkg/registry", true},
		{"pkg/source/github", "", "pkg/cli", true},
		{"pkg/source/github", "", "pkg/tui", true},
		{"pkg/cli", "", "pkg/app", false},
	} {
		path := []string{tc.from}
		if tc.via != "" {
			path = append(path, tc.via)
		}
		path = append(path, tc.to)
		t.Run(strings.Join(path, " → "), func(t *testing.T) {
			g := graph{}
			for i, name := range path {
				g[name] = nil
				if i > 0 {
					g[path[i-1]] = []string{name}
				}
			}
			err := g.check()
			if (err != nil) != tc.violation || (err != nil && !strings.Contains(err.Error(), strings.Join(path, " -> "))) {
				t.Fatalf("check() = %v, want violation %t with full path %v", err, tc.violation, path)
			}
		})
	}
}

// TestReadGraph rejects incomplete evidence even outside the guarded packages.
func TestReadGraph(t *testing.T) {
	const root = `{"GoFiles":["p.go"],"ImportPath":"` + module + `"}`
	for _, tc := range []struct {
		name, data string
	}{
		{"empty", ""},
		{"missing root", `{"GoFiles":["p.go"],"ImportPath":"` + module + `/pkg/app"}`},
		{"truncated", root + "{"},
		{"missing name", root + "{}"},
		{"incomplete", `{"GoFiles":["p.go"],"ImportPath":"` + module + `","Incomplete":true}`},
		{"missing dependency", `{"GoFiles":["p.go"],"ImportPath":"` + module + `","Imports":["` + module + `/pkg/app"]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := readGraph(strings.NewReader(tc.data)); err == nil {
				t.Fatal("accepted incomplete graph")
			}
		})
	}
}

// TestProductionPath verifies the route from go list records to a lint finding.
func TestProductionPath(t *testing.T) {
	data := strings.ReplaceAll(`
{"GoFiles":["p.go"],"ImportPath":"MODULE"}
{"GoFiles":["p.go"],"ImportPath":"MODULE/pkg/app","Imports":["MODULE/pkg/helper","fmt","MODULE-other/pkg/cli"],"TestImports":["MODULE/pkg/tui"]}
{"ImportPath":"MODULE/pkg/tracking","TestGoFiles":["p_test.go"]}
{"CgoFiles":["p.go"],"ImportPath":"MODULE/pkg/helper","Imports":["MODULE/pkg/source/github"]}
{"GoFiles":["p.go"],"ImportPath":"MODULE/pkg/source/github"}`, "MODULE", module)
	g, err := readGraph(strings.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := g["pkg/tracking"]; ok {
		t.Fatal("test-only package counted as production")
	}
	if err := g.check(); err == nil || !strings.Contains(err.Error(), "pkg/app -> pkg/helper -> pkg/source/github") {
		t.Fatalf("expected indirect provider import, got %v", err)
	}
}

// TestGuardedRoot distinguishes a planned package from one that disappeared.
func TestGuardedRoot(t *testing.T) {
	const root = "pkg/app"
	for _, tc := range []struct {
		name   string
		g      graph
		landed bool
		want   string
	}{
		{"pending", graph{}, false, ""},
		{"first appearance", graph{root: nil}, false, "mark pkg/app as landed"},
		{"no dependencies", graph{root: nil}, true, ""},
		{"renamed", graph{"pkg/application": nil}, true, "missing guarded package pkg/app"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.g.checkRoot(root, tc.landed)
			if (err != nil) != (tc.want != "") || (err != nil && !strings.Contains(err.Error(), tc.want)) {
				t.Fatalf("checkRoot() = %v, want %q", err, tc.want)
			}
		})
	}
}
