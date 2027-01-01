package discovery

import (
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

func TestGitIgnoredDirectoriesAreLeftOut(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	root := t.TempDir()
	write(t, root, map[string]string{
		".gitignore":                       "site/\nstorybook-static/\n*.log\n.env\n",
		"index.html":                       "<!doctype html><html></html>\n",
		"site/index.html":                  "<!doctype html><html></html>\n",
		"apps/ui/storybook-static/main.js": "x\n",
		"apps/ui/src/app.js":               "x\n",
		"apps/ui/debug.log":                "x\n",
		"docs/site-guide/page.html":        "<!doctype html><html></html>\n",
		".env":                             "DB_PASSWORD=x\n",
		"site/.env":                        "DB_PASSWORD=x\n",
	})
	git(t, root, "init", "-q")
	git(t, root, "add", "-A")
	git(t, root, "commit", "-qm", "init")
	p, err := Discover(root, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{".env", "apps/ui/debug.log", "apps/ui/storybook-static", "site", "site/.env"}; !slices.Equal(p.GitIgnored, want) {
		t.Fatalf("git ignored = %v, want %v", p.GitIgnored, want)
	}
	if len(p.FilesOf("env")) != 0 {
		t.Errorf("an env file ignored by git was inventoried: %v", p.FilesOf("env"))
	}
	for _, f := range append(p.FilesOf("source"), p.FilesOf("html")...) {
		if UnderGitIgnored(f, p.GitIgnored) {
			t.Errorf("%s is ignored by git but was inventoried", f)
		}
	}
	if UnderGitIgnored("docs/site-guide/page.html", p.GitIgnored) || !UnderGitIgnored("site/index.html", p.GitIgnored) {
		t.Error("ignored directories must match whole path segments from the root")
	}
	all, err := Discover(root, Options{IncludeIgnored: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(all.GitIgnored) != 0 || all.SourceFiles <= p.SourceFiles {
		t.Errorf("--include-ignored must audit ignored directories: %d vs %d source files", all.SourceFiles, p.SourceFiles)
	}
}

func TestIgnoreRulesOfAParentRepositoryLeaveNothingOut(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	parent := t.TempDir()
	write(t, parent, map[string]string{".gitignore": "*\n!.gitignore\n", "project/app.py": "print(1)\n"})
	git(t, parent, "init", "-q")
	git(t, parent, "add", ".gitignore")
	git(t, parent, "commit", "-qm", "init")
	p, err := Discover(filepath.Join(parent, "project"), Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.GitIgnored) != 0 || p.SourceFiles != 1 {
		t.Fatalf("a project absent from the committed tree must be audited whole: ignored %v, %d source files", p.GitIgnored, p.SourceFiles)
	}
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	base := []string{"-C", dir, "-c", "user.name=test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false"}
	if out, err := exec.Command("git", append(base, args...)...).CombinedOutput(); err != nil {
		t.Fatal(string(out))
	}
}
