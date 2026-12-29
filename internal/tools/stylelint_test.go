package tools_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/midsonlajeanty/releaseguard/internal/model"
)

func TestStylelintFindsCSSBugsWithoutProjectSettingsOrLinks(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "executed")
	outside := filepath.Join(t.TempDir(), "outside.css")
	if err := os.WriteFile(outside, []byte("a { colr: red; }\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	root := writeProject(t, map[string]string{
		"stylelint.config.js": "require('fs').writeFileSync(" + strconv.Quote(marker) + ", 'x'); module.exports = {rules: {}};\n",
		".stylelintignore":    "*.css\n",
		"web/a.css":           "a { colr: red; }\nb { color: #ggg; }\n",
		"web/broken.css":      "a { color: red;\n",
		"web/b.scss":          "$x: 1px;\na { margin: $x; }\n",
	})
	if err := os.Symlink(outside, filepath.Join(root, "web", "linked.css")); err != nil {
		t.Skip(err)
	}
	out := runTool(t, "stylelint", root, model.NetworkOff)
	if out.Status != model.ExecOK || len(out.Findings) != 3 || !found(out.Findings, expectation{"stylelint.property-no-unknown", "web/a.css", 1}) || !found(out.Findings, expectation{"stylelint.color-no-invalid-hex", "web/a.css", 2}) {
		t.Fatalf("status %s: %s %+v", out.Status, out.Reason, out.Findings)
	}
	var unanalyzed []string
	for _, u := range out.Unanalyzed {
		unanalyzed = append(unanalyzed, u.Path)
	}
	if strings.Join(unanalyzed, ",") != "web/broken.css,web/b.scss" {
		t.Errorf("unanalyzed %v", unanalyzed)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Error("the project's Stylelint configuration ran")
	}
}

func TestProjectStylelintUsesTheProjectSettings(t *testing.T) {
	binary, err := exec.LookPath("stylelint")
	if err != nil {
		t.Skip("stylelint not installed")
	}
	script, err := filepath.EvalSymlinks(binary)
	if err != nil || filepath.Base(script) != "stylelint.mjs" {
		t.Skipf("no stylelint.mjs behind %s", binary)
	}
	root := writeProject(t, map[string]string{
		"package.json": `{"name":"p"}`, ".stylelintrc.json": `{"rules": {"color-named": "never"}}`,
		"a.css": "a { color: red; }\n", "node_modules/keep": "",
	})
	if err := os.Symlink(filepath.Dir(filepath.Dir(script)), filepath.Join(root, "node_modules", "stylelint")); err != nil {
		t.Skip(err)
	}
	out := runTool(t, "stylelint-project", root, model.NetworkOff)
	if out.Status != model.ExecOK || len(out.Findings) != 1 || !found(out.Findings, expectation{"stylelint-project.color-named", "a.css", 1}) {
		t.Fatalf("status %s: %s %+v", out.Status, out.Reason, out.Findings)
	}
}

func TestNuHtmlCheckerValidatesWholeDocumentsOnly(t *testing.T) {
	root := writeProject(t, map[string]string{
		"web/index.html":      "<!doctype html>\n<html lang=\"en\"><head><title>x</title></head>\n<body><img src=\"a.png\"></body></html>\n",
		"web/fragment.html":   "<div><span>a component template</div>\n",
		"web/base.html":       "<!doctype html>\n<html lang=\"en\"><head><title>{{ title }}</title></head><body></body></html>\n",
		"web/clean.htm":       "<!doctype html>\n<html lang=\"en\"><head><title>ok</title></head><body><p>ok</p></body></html>\n",
		"node_modules/x.html": "<!doctype html><p></div>\n",
	})
	out := runTool(t, "vnu", root, model.NetworkOff)
	if out.Status != model.ExecOK || len(out.Findings) != 1 || !found(out.Findings, expectation{"vnu.error", "web/index.html", 3}) {
		t.Fatalf("status %s: %s %+v", out.Status, out.Reason, out.Findings)
	}
	if len(out.Unanalyzed) != 1 || out.Unanalyzed[0].Path != "web/base.html" {
		t.Errorf("unanalyzed %+v", out.Unanalyzed)
	}
}
