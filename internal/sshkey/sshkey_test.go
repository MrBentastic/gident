package sshkey

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MrBentastic/gident/internal/profile"
)

var entries = []profile.Entry{{ID: "work", Profile: profile.Profile{Host: "github.com", HostAlias: "github-work"}}}

func sshConfig(t *testing.T, content string) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	path := filepath.Join(home, ".ssh", "config")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestSyncConfigKeepsUserEntries(t *testing.T) {
	path := sshConfig(t, "Host before\n    User a\n")
	if err := SyncConfig(entries); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(read(t, path)+"\nHost after\n    User b\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := SyncConfig(entries); err != nil {
		t.Fatal(err)
	}
	first := read(t, path)
	for _, want := range []string{"Host before\n    User a\n", "Host github-work\n    HostName github.com\n", "Host after\n    User b\n"} {
		if !strings.Contains(first, want) {
			t.Errorf("missing %q in:\n%s", want, first)
		}
	}
	if err := SyncConfig(entries); err != nil {
		t.Fatal(err)
	}
	if second := read(t, path); second != first {
		t.Errorf("sync is not stable:\n%s\n---\n%s", first, second)
	}
}

func TestSyncConfigRefusesDamagedBlock(t *testing.T) {
	for name, content := range map[string]string{
		"missing end":   blockStart + "\nHost x\nHost important\n    User keep\n",
		"missing start": "Host x\n" + blockEnd + "\nHost important\n    User keep\n",
	} {
		t.Run(name, func(t *testing.T) {
			path := sshConfig(t, content)
			if err := SyncConfig(entries); !errors.Is(err, errDamagedBlock) {
				t.Fatalf("err = %v, want errDamagedBlock", err)
			}
			if got := read(t, path); got != content {
				t.Errorf("file changed:\n%s", got)
			}
		})
	}
}

func TestSyncConfigFollowsSymlink(t *testing.T) {
	path := sshConfig(t, "")
	target := filepath.Join(t.TempDir(), "dotfiles-config")
	if err := os.Rename(path, target); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, path); err != nil {
		t.Skip("symlinks are not available")
	}
	if err := SyncConfig(entries); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Lstat(path); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Error("symlink was replaced by a regular file")
	}
	if !strings.Contains(read(t, target), "Host github-work") {
		t.Error("symlink target was not updated")
	}
}
