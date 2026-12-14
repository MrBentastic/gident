package main

import (
	"testing"

	"github.com/MrBentastic/gident/internal/profile"
)

func testApp(t *testing.T) *app {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir+"/.config")

	a, err := newApp()
	if err != nil {
		t.Fatalf("newApp: %v", err)
	}
	return a
}

func TestResolveCloneProfile(t *testing.T) {
	a := testApp(t)

	if err := a.store.Create("github_professional", profile.Profile{
		Name: "MrBentastic", Email: "e@x.com", Provider: "github", Host: "github.com", HostAlias: "github-professional",
	}); err != nil {
		t.Fatal(err)
	}
	if err := a.store.Create("gitlab_personal", profile.Profile{
		Name: "Samuel Doe", Email: "e@x.com", Provider: "gitlab", Host: "gitlab.com", HostAlias: "gitlab-personal",
	}); err != nil {
		t.Fatal(err)
	}

	id, _, err := resolveCloneProfile(a, "git@github.com:user/repo.git", "")
	if err != nil || id != "github_professional" {
		t.Fatalf("github URL: got id=%q err=%v, want github_professional", id, err)
	}

	id, _, err = resolveCloneProfile(a, "git@gitlab.com:group/repo.git", "")
	if err != nil || id != "gitlab_personal" {
		t.Fatalf("gitlab URL: got id=%q err=%v, want gitlab_personal", id, err)
	}

	id, _, err = resolveCloneProfile(a, "git@bitbucket.org:user/repo.git", "gitlab_personal")
	if err != nil || id != "gitlab_personal" {
		t.Fatalf("explicit override: got id=%q err=%v, want gitlab_personal", id, err)
	}

	if _, _, err := resolveCloneProfile(a, "git@bitbucket.org:user/repo.git", ""); err == nil {
		t.Fatal("expected error for unmatched host with no default set")
	}

	if err := a.store.SetDefault("github_professional"); err != nil {
		t.Fatal(err)
	}
	id, _, err = resolveCloneProfile(a, "git@bitbucket.org:user/repo.git", "")
	if err != nil || id != "github_professional" {
		t.Fatalf("default fallback: got id=%q err=%v, want github_professional", id, err)
	}
}
