package github_test

import (
	"strings"
	"testing"

	"github.com/madflojo/unfinished/pkg/source"
	"github.com/madflojo/unfinished/pkg/source/github"
)

func FuzzParseURL(f *testing.F) {
	f.Add("https://github.com/Org/Repo/pull/0007/")
	f.Add("https://git.example:8443/a/b/pull/2")
	f.Add("https://unknown.example/a/b/pull/1")
	f.Fuzz(func(t *testing.T, raw string) {
		const enterprise = "git.example:8443"
		ref, err := github.ParseURL(raw, enterprise)
		if err != nil {
			if err != source.ErrInvalidRef || ref != (source.Ref{}) {
				t.Fatal("unexpected rejection", ref, err)
			}
			return
		}
		if ref.Host != "github.com" && ref.Host != enterprise {
			t.Fatal("unconfigured host", ref.Host)
		}
		canonical := "https://" + ref.Host + "/" + strings.Replace(ref.Key, "#", "/pull/", 1)
		if got, err := github.ParseURL(canonical, enterprise); err != nil || got != ref {
			t.Fatal("unstable reference", ref, got, err)
		}
	})
}
