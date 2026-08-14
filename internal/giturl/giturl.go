// Package giturl extracts and rewrites the host component of git remote URLs,
// supporting scp-like (git@host:path), ssh://, and https:// forms.
package giturl

import (
	"net/url"
	"regexp"
	"strings"
)

var scpLikeHost = regexp.MustCompile(`^([\w.-]+@)?([\w.-]+):(.*)$`)

func ExtractHost(rawURL string) string {
	if u, err := url.Parse(rawURL); err == nil && u.Scheme != "" && u.Host != "" {
		return u.Hostname()
	}
	if m := scpLikeHost.FindStringSubmatch(rawURL); m != nil {
		return m[2]
	}
	return ""
}

// RewriteHost replaces the host component of a git remote URL, preserving the
// rest of the URL (scp-like, ssh://, or https:// forms).
func RewriteHost(rawURL, newHost string) string {
	if u, err := url.Parse(rawURL); err == nil && u.Scheme != "" && u.Host != "" {
		if port := u.Port(); port != "" {
			u.Host = newHost + ":" + port
		} else {
			u.Host = newHost
		}
		return u.String()
	}
	if m := scpLikeHost.FindStringSubmatch(rawURL); m != nil {
		return m[1] + newHost + ":" + m[3]
	}
	return rawURL
}

func RepoName(rawURL string) string {
	trimmed := strings.TrimSuffix(rawURL, ".git")
	trimmed = strings.TrimSuffix(trimmed, "/")
	idx := strings.LastIndexAny(trimmed, "/:")
	if idx == -1 || idx == len(trimmed)-1 {
		return trimmed
	}
	return trimmed[idx+1:]
}
