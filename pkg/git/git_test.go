package git

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestClientCacheHitFetchesFromCurrentRemote(t *testing.T) {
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

	c, err := NewClientWithDir(oldBase, "github", t.TempDir())
	if err != nil {
		t.Fatalf("creating client: %v", err)
	}
	c.SetCredentials("", func() []byte {
		return nil
	})

	cases := []struct {
		name  string
		clone func() (*Repo, error)
	}{
		{
			name: "Clone",
			clone: func() (*Repo, error) {
				return c.Clone("org/repo")
			},
		},
		{
			name: "SparseClone",
			clone: func() (*Repo, error) {
				return c.SparseClone("org/repo", []string{"/*"})
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c.SetRemote(oldBase)
			if _, err := tc.clone(); err != nil {
				t.Fatalf("first clone: %v", err)
			}

			c.SetRemote(newBase)
			r, err := tc.clone()
			if err != nil {
				t.Fatalf("second clone: %v", err)
			}
			got := runGit(t, r.Dir, "log", "-1", "--format=%s", "origin/main")
			if got != "second" {
				t.Errorf("origin/main is at %q, want %q", got, "second")
			}
		})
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
