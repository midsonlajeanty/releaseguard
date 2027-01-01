package discovery

import (
	"os/exec"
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
	})
	for _, args := range [][]string{{"init", "-q"}, {"add", "-A"}} {
		if out, err := exec.Command("git", append([]string{"-C", root}, args...)...).CombinedOutput(); err != nil {
			t.Fatal(string(out))
		}
	}
	p, err := Discover(root, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{".env", "apps/ui/debug.log", "apps/ui/storybook-static", "site"}; !slices.Equal(p.GitIgnored, want) {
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
