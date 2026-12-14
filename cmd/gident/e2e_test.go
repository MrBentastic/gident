package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MrBentastic/gident/internal/sshkey"
)

const runMainEnv = "GIDENT_TEST_RUN_MAIN"

// TestMain lets the test binary act as gident itself, so hooks can call it back.
func TestMain(m *testing.M) {
	if os.Getenv(runMainEnv) != "" {
		main()
		return
	}
	os.Exit(m.Run())
}

type sandbox struct {
	t    *testing.T
	home string
	repo string
}

func newSandbox(t *testing.T) *sandbox {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("AppData", filepath.Join(home, "AppData"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", "unix:path=/nonexistent")
	t.Setenv("SSH_AUTH_SOCK", "")
	t.Setenv(runMainEnv, "1")

	s := &sandbox{t: t, home: home, repo: filepath.Join(home, "repo with space")}
	if err := os.MkdirAll(s.repo, 0o755); err != nil {
		t.Fatal(err)
	}
	s.mustGit("init", "-q")
	return s
}

func (s *sandbox) exec(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = s.repo
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func (s *sandbox) git(args ...string) (string, error) { return s.exec("git", args...) }

func (s *sandbox) mustGit(args ...string) string {
	s.t.Helper()
	out, err := s.git(args...)
	if err != nil {
		s.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return out
}

func (s *sandbox) mustGident(args ...string) string {
	s.t.Helper()
	out, err := s.exec(os.Args[0], args...)
	if err != nil {
		s.t.Fatalf("gident %v: %v\n%s", args, err, out)
	}
	return out
}

func (s *sandbox) newProfile(id string, extra ...string) {
	s.t.Helper()
	args := []string{"new", id, "--name", "Name " + id, "--email", id + "@example.com", "--provider", "github"}
	s.mustGident(append(args, extra...)...)
}

func (s *sandbox) commit(args ...string) (string, error) {
	return s.git(append([]string{"commit", "--allow-empty", "-m", "test"}, args...)...)
}

func TestGuardRefusesWrongIdentity(t *testing.T) {
	s := newSandbox(t)
	s.newProfile("work")
	s.newProfile("home")
	s.mustGident("use", "work")

	if out, err := s.commit(); err != nil {
		t.Fatalf("matching identity refused: %v\n%s", err, out)
	}

	s.mustGit("config", "user.email", "home@example.com")
	out, err := s.commit()
	if err == nil {
		t.Fatal("commit with the wrong email was accepted")
	}
	for _, want := range []string{"work@example.com", "home@example.com", "gident use work"} {
		if !strings.Contains(out, want) {
			t.Errorf("refusal does not mention %q:\n%s", want, out)
		}
	}

	s.mustGident("use", "work")
	if out, err := s.commit("--author", "Colleague <colleague@example.com>"); err != nil {
		t.Fatalf("commit on behalf of another author refused: %v\n%s", err, out)
	}
	if out, err := s.git("-c", "user.email=other@example.com", "commit", "--allow-empty", "-m", "x"); err == nil {
		t.Fatalf("one-off identity override was accepted:\n%s", out)
	}
}

func TestGuardOffIsRemembered(t *testing.T) {
	s := newSandbox(t)
	s.newProfile("work")
	s.mustGident("use", "work")
	s.mustGident("guard", "off")
	s.mustGident("use", "work")
	s.mustGit("config", "user.email", "other@example.com")
	if out, err := s.commit(); err != nil {
		t.Fatalf("guard is off but the commit was refused: %v\n%s", err, out)
	}

	s.mustGident("guard", "on")
	if _, err := s.commit(); err == nil {
		t.Fatal("guard is on again but the commit was accepted")
	}
}

func TestGuardKeepsExistingHook(t *testing.T) {
	s := newSandbox(t)
	s.newProfile("work")
	hook := filepath.Join(s.repo, ".git", "hooks", "pre-commit")
	original := "#!/bin/sh\nset -e\ntouch hook-ran\n"
	if err := os.MkdirAll(filepath.Dir(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(hook, []byte(original), 0o755); err != nil {
		t.Fatal(err)
	}

	s.mustGident("use", "work")
	s.mustGident("use", "work")
	if out, err := s.commit(); err != nil {
		t.Fatalf("commit: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(s.repo, "hook-ran")); err != nil {
		t.Error("the original hook did not run")
	}

	s.mustGident("guard", "off")
	got, err := os.ReadFile(hook)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != original {
		t.Errorf("hook not restored:\n%s", got)
	}
}

func TestGuardLeavesSharedHooksAlone(t *testing.T) {
	s := newSandbox(t)
	s.newProfile("work")
	s.mustGit("config", "core.hooksPath", ".husky/_")
	if out := s.mustGident("use", "work"); !strings.Contains(out, "gident guard verify") {
		t.Errorf("no hint about the shared hooks:\n%s", out)
	}
	if _, err := os.Stat(filepath.Join(s.repo, ".husky")); err == nil {
		t.Error("gident wrote into a shared hooks directory")
	}
}

func TestGuardInWorktree(t *testing.T) {
	s := newSandbox(t)
	s.newProfile("work")
	s.mustGident("use", "work")
	if out, err := s.commit(); err != nil {
		t.Fatalf("commit: %v\n%s", err, out)
	}
	tree := filepath.Join(s.home, "tree")
	s.mustGit("worktree", "add", "-q", tree)
	s.repo = tree
	s.mustGident("use", "work")
	s.mustGit("config", "user.name", "Someone")
	if _, err := s.commit(); err == nil {
		t.Fatal("wrong identity accepted in a worktree")
	}
}

func TestSigningFollowsTheProfile(t *testing.T) {
	s := newSandbox(t)
	s.newProfile("work", "--sign")
	s.newProfile("home")

	s.mustGident("use", "work")
	if out, err := s.commit(); err != nil {
		t.Fatalf("signed commit: %v\n%s", err, out)
	}
	if out := s.mustGit("verify-commit", "-v", "HEAD"); !strings.Contains(out, "work@example.com") {
		t.Errorf("signature not attributed to the profile:\n%s", out)
	}
	s.mustGit("tag", "-m", "v1", "v1")
	s.mustGit("verify-tag", "v1")
	s.mustGident("check")

	s.mustGident("use", "home")
	if out, err := s.commit(); err != nil {
		t.Fatalf("unsigned commit: %v\n%s", err, out)
	}
	if _, err := s.git("verify-commit", "HEAD"); err == nil {
		t.Error("commit still signed after switching to a profile without signing")
	}
}

func TestPassphraseProtectsTheKey(t *testing.T) {
	s := newSandbox(t)
	if _, err := sshkey.Generate("work", "work@example.com", "correct horse"); err != nil {
		t.Fatal(err)
	}
	priv, _, err := sshkey.KeyPaths("work")
	if err != nil {
		t.Fatal(err)
	}
	if out, err := s.exec("ssh-keygen", "-y", "-P", "correct horse", "-f", priv); err != nil {
		t.Errorf("passphrase does not open the key: %v\n%s", err, out)
	}
	if _, err := s.exec("ssh-keygen", "-y", "-P", "", "-f", priv); err == nil {
		t.Error("key is not protected")
	}
}

func TestSigningKeepsForeignSettings(t *testing.T) {
	s := newSandbox(t)
	s.newProfile("work")
	s.mustGit("config", "user.signingkey", "ABCDEF")
	s.mustGident("use", "work")
	if got := strings.TrimSpace(s.mustGit("config", "user.signingkey")); got != "ABCDEF" {
		t.Errorf("user.signingkey = %q, want it untouched", got)
	}
}

func (s *sandbox) newRepo(name, profile string) string {
	s.t.Helper()
	s.repo = filepath.Join(s.home, name)
	if err := os.MkdirAll(s.repo, 0o755); err != nil {
		s.t.Fatal(err)
	}
	s.mustGit("init", "-q")
	s.mustGident("use", profile)
	return s.repo
}

func (s *sandbox) emailIn(repo string) string {
	s.t.Helper()
	return strings.TrimSpace(s.mustGit("-C", repo, "config", "user.email"))
}

func TestEditUpdatesKnownRepos(t *testing.T) {
	s := newSandbox(t)
	s.newProfile("work")
	s.newProfile("home")
	first, second := s.newRepo("first", "work"), s.newRepo("second", "work")
	other, gone := s.newRepo("other", "home"), s.newRepo("gone", "work")
	s.repo = s.home
	if err := os.RemoveAll(gone); err != nil {
		t.Fatal(err)
	}

	out := s.mustGident("edit", "work", "--email", "new@example.com")
	if !strings.Contains(out, "first") || !strings.Contains(out, "second") {
		t.Errorf("outdated repos not listed:\n%s", out)
	}
	if strings.Contains(out, "other") || strings.Contains(out, "gone") {
		t.Errorf("unrelated repos listed:\n%s", out)
	}
	if got := s.emailIn(first); got != "work@example.com" {
		t.Errorf("repo updated without confirmation: %s", got)
	}

	s.mustGident("edit", "work", "--yes")
	for _, repo := range []string{first, second} {
		if got := s.emailIn(repo); got != "new@example.com" {
			t.Errorf("%s: email = %s, want new@example.com", repo, got)
		}
	}
	if got := s.emailIn(other); got != "home@example.com" {
		t.Errorf("repo of another profile changed: %s", got)
	}

	if out := s.mustGident("edit", "work", "--tags", "client"); strings.Contains(out, "first") {
		t.Errorf("up to date repos listed:\n%s", out)
	}

	s.mustGident("edit", "work", "--sign", "--yes")
	if got := strings.TrimSpace(s.mustGit("-C", first, "config", "commit.gpgsign")); got != "true" {
		t.Errorf("signing not applied to the known repos: %q", got)
	}
}

func TestCloneIsRemembered(t *testing.T) {
	s := newSandbox(t)
	s.newProfile("work")
	s.mustGident("use", "work")
	s.mustGit("commit", "--allow-empty", "-q", "-m", "x")
	source := s.repo
	s.repo = s.home
	s.mustGident("clone", source, "copy", "--profile", "work")
	s.mustGident("edit", "work", "--email", "new@example.com", "--yes")
	if got := s.emailIn(filepath.Join(s.home, "copy")); got != "new@example.com" {
		t.Errorf("cloned repo not updated: %s", got)
	}
}
