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

// RewriteHost points a git remote URL at an SSH host alias. HTTP(S) URLs become
// scp-like SSH URLs, because an alias from ~/.ssh/config only exists for SSH.
func RewriteHost(rawURL, newHost string) string {
	if u, err := url.Parse(rawURL); err == nil && u.Scheme != "" && u.Host != "" {
		if u.Scheme == "https" || u.Scheme == "http" {
			return "git@" + newHost + ":" + strings.TrimPrefix(u.Path, "/")
		}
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
