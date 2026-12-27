package github_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/madflojo/unfinished/pkg/source"
	"github.com/madflojo/unfinished/pkg/source/github"
)

func ExampleParseURL() {
	ref, err := github.ParseURL("https://git.example.org:8443/Team/App/pull/007/", "git.example.org:8443")
	if err != nil {
		panic(err)
	}
	fmt.Println(ref.Host, ref.Key)
	// Output: git.example.org:8443 team/app#7
}

func TestParseURL(t *testing.T) {
	const cloud = "https://github.com"
	for _, tc := range []struct{ raw, host, key string }{
		{"HTTPS://GitHub.COM:443/Org/Lib.X_y-z/pull/00042/", "github.com", "org/lib.x_y-z#42"},
		{cloud + "/a/b/pull/1", "github.com", "a/b#1"},
		{"https://Git.Example/a/b/pull/1", "git.example", "a/b#1"},
		{"https://git.example:8443/a/b/pull/1", "git.example:8443", "a/b#1"},
		{"https://[::1]:8080/a/b/pull/1", "[::1]:8080", "a/b#1"},
	} {
		got, err := github.ParseURL(tc.raw, "git.example", "git.example:8443", "[::1]:8080")
		if err != nil || got != (source.Ref{Provider: "github", Kind: "pull_request", Host: tc.host, Key: tc.key}) {
			t.Errorf("%s: %+v %v", tc.raw, got, err)
		}
	}

	for _, raw := range []string{
		"", "http://github.com/a/b/pull/1", "https://github.com.evil/a/b/pull/1", "https://unknown.example/a/b/pull/1",
		"https://git.example:8443:443/a/b/pull/1", "https://git.example:0/a/b/pull/1", "https://git.example:65536/a/b/pull/1",
		"https://git.example/a/b/pull/1", "https://git.example:8444/a/b/pull/1", "https://github.com:8443/a/b/pull/1",
		"https://user:secret@github.com/a/b/pull/1", "https://@github.com/a/b/pull/1", "https://github.com:/a/b/pull/1",
		"https://K.example/a/b/pull/1", cloud + "/a/b/pull/1?", cloud + "/a/b/pull/1?x", cloud + "/a/b/pull/1#", cloud + "/a/b/pull/1#x",
		cloud + "//b/pull/1", cloud + "/a//pull/1", cloud + "/./b/pull/1", cloud + "/a/../pull/1", cloud + "/a/b/issues/1",
		cloud + "/a/b/pull/1//", cloud + "/a/b/pull/1/files", cloud + "/a/b/pull/+1", cloud + "/a/b/pull/0", cloud + "/a/b/pull/",
		cloud + "/a%2Fb/c/pull/1", cloud + "/a/b/pull/%31", cloud + "/a/b\\c/pull/1", cloud + "/a/b/pull/1\n",
	} {
		got, err := github.ParseURL(raw, "git.example:8443", "k.example")
		if !errors.Is(err, source.ErrInvalidRef) || got != (source.Ref{}) {
			t.Errorf("%q: %+v %v", raw, got, err)
		}
	}
}
