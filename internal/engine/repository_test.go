package engine

import (
	"context"
	"os/exec"
	"strings"
	"testing"
)

func TestGitHubRepository(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	cases := []struct{ env, remote, want string }{
		{"acme/tool", "", "acme/tool"},
		{"../x", "https://github.com/acme/tool.git", "acme/tool"},
		{"a/b/c", "https://github.com/acme/tool.git", "acme/tool"},
		{"", "https://github.com/acme/tool.git", "acme/tool"},
		{"", "git@github.com:acme/tool.git", "acme/tool"},
		{"", "ssh://git@github.com/acme/tool", "acme/tool"},
		{"", "https://x-access-token:SECRET@github.com/acme/tool.git", "acme/tool"},
		{"", "https://gitlab.com/acme/tool.git", ""},
		{"", "", ""},
	}
	for _, c := range cases {
		root := t.TempDir()
		gitIn(t, root, "init", "-q")
		if c.remote != "" {
			gitIn(t, root, "remote", "add", "origin", c.remote)
		}
		t.Setenv("GITHUB_REPOSITORY", c.env)
		got := githubRepository(context.Background(), root)
		if got != c.want || strings.Contains(got, "SECRET") {
			t.Errorf("env %q remote %q: got %q, want %q", c.env, c.remote, got, c.want)
		}
	}
}
