// Package github translates GitHub pull requests into source references.
package github

import (
	"net"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/madflojo/unfinished/pkg/source"
)

var pullPath = regexp.MustCompile(`^/([a-zA-Z0-9_-]+)/([a-zA-Z0-9_.-]+)/pull/0*([1-9][0-9]*)/?$`)

// ParseURL returns the canonical reference for an HTTPS pull request URL.
// It accepts github.com and trusted Enterprise authorities supplied by the
// caller in lowercase, with any nondefault port. It performs no I/O.
// Invalid URLs and unconfigured authorities return source.ErrInvalidRef.
func ParseURL(raw string, enterprise ...string) (source.Ref, error) {
	// Reject even empty query and fragment delimiters, escaped paths and
	// non-ASCII characters that could fold to an allowed hostname.
	if strings.ContainsAny(raw, "?#%") || strings.ContainsFunc(raw, func(r rune) bool { return r > 127 }) {
		return source.Ref{}, source.ErrInvalidRef
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Hostname() == "" || strings.HasSuffix(u.Host, ":") {
		return source.Ref{}, source.ErrInvalidRef
	}

	host := strings.ToLower(u.Host)
	if port := u.Port(); port != "" {
		if _, _, err := net.SplitHostPort(host); err != nil {
			return source.Ref{}, source.ErrInvalidRef
		}
		n, err := strconv.ParseUint(port, 10, 16)
		if err != nil || n == 0 || port[0] == '0' {
			return source.Ref{}, source.ErrInvalidRef
		}
		if n == 443 {
			host = strings.TrimSuffix(host, ":443")
		}
	}
	if host != "github.com" && !slices.Contains(enterprise, host) {
		return source.Ref{}, source.ErrInvalidRef
	}

	parts := pullPath.FindStringSubmatch(u.Path)
	if parts == nil || parts[2] == "." || parts[2] == ".." {
		return source.Ref{}, source.ErrInvalidRef
	}
	key := strings.ToLower(parts[1]+"/"+parts[2]) + "#" + parts[3]
	return source.Ref{Provider: "github", Host: host, Kind: "pull_request", Key: key}, nil
}
