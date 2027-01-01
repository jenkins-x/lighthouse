package git

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestClientForCacheHitFetchesFromCurrentRemote(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_AUTHOR_NAME", "test")
	t.Setenv("GIT_AUTHOR_EMAIL", "test@example.com")
	t.Setenv("GIT_COMMITTER_NAME", "test")
	t.Setenv("GIT_COMMITTER_EMAIL", "test@example.com")

	oldBase := t.TempDir()
	newBase := t.TempDir()
	oldRepo := filepath.Join(oldBase, "org", "repo")
	newRepo := filepath.Join(newBase, "org", "repo")
	runGit(t, "", "init", "--initial-branch=main", oldRepo)
	runGit(t, oldRepo, "commit", "--allow-empty", "-m", "first")
	runGit(t, "", "clone", oldRepo, newRepo)
	runGit(t, newRepo, "commit", "--allow-empty", "-m", "second")

	remotes := &pathResolverFactory{baseDir: oldBase}
	f, err := NewLocalClientFactory(oldBase, nil, func(b []byte) []byte {
		return b
	})
	if err != nil {
		t.Fatalf("creating client factory: %v", err)
	}
	t.Cleanup(func() {
		if err := f.Clean(); err != nil {
			t.Errorf("cleaning up: %v", err)
		}
	})
	f.(*clientFactory).remotes = remotes

	first, err := f.ClientFor("org", "repo", nil)
	if err != nil {
		t.Fatalf("first clone: %v", err)
	}
	t.Cleanup(func() {
		if err := first.Clean(); err != nil {
			t.Errorf("cleaning up: %v", err)
		}
	})

	remotes.baseDir = newBase
	second, err := f.ClientFor("org", "repo", nil)
	if err != nil {
		t.Fatalf("second clone: %v", err)
	}
	t.Cleanup(func() {
		if err := second.Clean(); err != nil {
			t.Errorf("cleaning up: %v", err)
		}
	})
	got := runGit(t, second.Directory(), "log", "-1", "--format=%s", "origin/main")
	if got != "second" {
		t.Errorf("origin/main is at %q, want %q", got, "second")
	}
}

func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}
