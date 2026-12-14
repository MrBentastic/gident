package giturl

import "testing"

func TestExtractHost(t *testing.T) {
	cases := map[string]string{
		"git@github.com:user/repo.git":       "github.com",
		"git@github-professional:user/r.git": "github-professional",
		"https://gitlab.com/group/repo.git":  "gitlab.com",
		"ssh://git@github.com/user/repo.git": "github.com",
	}
	for in, want := range cases {
		if got := ExtractHost(in); got != want {
			t.Errorf("ExtractHost(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRewriteHost(t *testing.T) {
	cases := []struct{ in, host, want string }{
		{"git@github.com:user/repo.git", "github-professional", "git@github-professional:user/repo.git"},
		{"https://github.com/user/repo.git", "github-professional", "git@github-professional:user/repo.git"},
		{"ssh://git@github.com/user/repo.git", "github-professional", "ssh://git@github-professional/user/repo.git"},
		{"git@gitlab.com:group/sub/repo.git", "gitlab-personal", "git@gitlab-personal:group/sub/repo.git"},
	}
	for _, c := range cases {
		if got := RewriteHost(c.in, c.host); got != c.want {
			t.Errorf("RewriteHost(%q, %q) = %q, want %q", c.in, c.host, got, c.want)
		}
	}
}

func TestRepoName(t *testing.T) {
	cases := map[string]string{
		"git@github.com:user/repo.git":      "repo",
		"https://gitlab.com/group/repo.git": "repo",
		"git@gitlab.com:group/sub/repo":     "repo",
	}
	for in, want := range cases {
		if got := RepoName(in); got != want {
			t.Errorf("RepoName(%q) = %q, want %q", in, got, want)
		}
	}
}
