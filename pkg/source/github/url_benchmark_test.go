package github_test

import (
	"testing"

	"github.com/madflojo/unfinished/pkg/source/github"
)

func BenchmarkParseURL(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, err := github.ParseURL("https://git.example:8443/Team/App/pull/007/", "git.example:8443"); err != nil {
			b.Fatal(err)
		}
	}
}
