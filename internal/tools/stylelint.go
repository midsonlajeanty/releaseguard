package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/midsonlajeanty/releaseguard/internal/discovery"
	"github.com/midsonlajeanty/releaseguard/internal/model"
)

type stylelintAdapter struct{}

const (
	stylelintProblems = 2
	stylelintSyntax   = "CssSyntaxError"
)

// stylelintRules are the bug rules of stylelint-config-recommended 19.1; its style rules (empty blocks and comments, specificity order) are left out.
var stylelintRules = map[string]any{
	"annotation-no-unknown": true, "at-charset-rule-no-invalid": true, "at-rule-descriptor-no-unknown": true, "at-rule-descriptor-value-no-unknown": true,
	"at-rule-no-deprecated": true, "at-rule-no-unknown": true, "at-rule-prelude-no-invalid": []any{true, map[string]any{"ignoreAtRules": []string{"media"}}},
	"color-no-invalid-hex": true, "custom-property-no-missing-var-function": true, "declaration-block-no-duplicate-custom-properties": true,
	"declaration-block-no-duplicate-properties":         []any{true, map[string]any{"ignore": []string{"consecutive-duplicates-with-different-syntaxes"}}},
	"declaration-block-no-shorthand-property-overrides": true, "declaration-property-value-keyword-no-deprecated": true, "declaration-property-value-no-unknown": true,
	"font-family-no-duplicate-names": true, "font-family-no-missing-generic-family-keyword": true, "function-calc-no-unspaced-operator": true,
	"keyframe-block-no-duplicate-selectors": true, "keyframe-declaration-no-important": true, "media-feature-name-no-unknown": true,
	"media-feature-name-value-no-unknown": true, "media-query-no-invalid": true, "media-type-no-deprecated": true, "named-grid-areas-no-invalid": true,
	"nesting-selector-no-missing-scoping-root": true, "no-duplicate-at-import-rules": true, "no-duplicate-selectors": true,
	"no-invalid-double-slash-comments": true, "no-invalid-position-at-import-rule": true, "no-invalid-position-declaration": true, "no-irregular-whitespace": true,
	"property-no-deprecated": true, "property-no-unknown": true, "selector-anb-no-unmatchable": true, "selector-no-deprecated": true, "selector-no-invalid": true,
	"selector-no-unmatchable": true, "selector-pseudo-class-no-unknown": true, "selector-pseudo-element-no-unknown": true,
	"selector-type-no-unknown": []any{true, map[string]any{"ignore": []string{"custom-elements"}}},
	"string-no-newline":        []any{true, map[string]any{"ignore": []string{"at-rule-preludes", "declaration-values"}}},
	"syntax-string-no-invalid": true, "value-no-invalid": true,
}

func (stylelintAdapter) Definition() Definition {
	return Definition{
		ID: "stylelint", Name: "Stylelint", Kind: "external", Binary: "stylelint", Homepage: "https://stylelint.io",
		License: "MIT", Capabilities: []string{"css-lint"}, Platforms: allPlatforms,
		Install: []string{"npm install -g stylelint"}, Network: "none",
		Risk: RiskPassive, Timeout: 5 * time.Minute, Status: StatusTested, OutputFormat: "json", OnError: "control marked ERROR", VersionArgs: []string{"--version"},
		Notes: "Runs on a copy of the plain CSS files with ReleaseGuard's own configuration: the bug rules of stylelint-config-recommended, no style rules, no plugins. The project's Stylelint settings are ignored. SCSS, Sass and Less need the project's syntax: they are listed as not analyzed, and --allow-exec runs the project's own Stylelint on them.",
	}
}

func (stylelintAdapter) Applicable(p model.ProjectProfile) (bool, string) {
	for _, l := range p.Languages {
		if l.Name == "CSS" {
			return true, ""
		}
	}
	return false, "no CSS files"
}

func (stylelintAdapter) Run(ctx context.Context, rc RunContext) (Output, error) {
	var files, other []string
	for _, f := range rc.Profile.FilesOf(discovery.GroupCSS) {
		switch {
		case isIgnoredPath(f):
		case strings.EqualFold(path.Ext(f), ".css"):
			files = append(files, f)
		default:
			other = append(other, f)
		}
	}
	if len(files) == 0 {
		return Output{Status: model.ExecNoInput, Reason: "no plain CSS file outside ignored directories"}, nil
	}
	cfg, err := json.Marshal(map[string]any{"rules": stylelintRules})
	if err != nil {
		return Output{}, err
	}
	if err := os.WriteFile(filepath.Join(rc.TempDir, "stylelint.json"), cfg, 0o600); err != nil {
		return Output{}, err
	}
	if err := os.WriteFile(filepath.Join(rc.TempDir, "stylelintignore"), nil, 0o600); err != nil {
		return Output{}, err
	}
	// Stylelint follows links while expanding a pattern, so it reads a copy of the regular files discovery found.
	src := filepath.Join(rc.TempDir, "src")
	if err := mirror(rc.Root, src, files); err != nil {
		return Output{}, err
	}
	out, err := run(ctx, rc, rc.TempDir, nil, "--config", "stylelint.json", "--ignore-path", "stylelintignore", "--formatter", "json",
		"--allow-empty-input", "--no-color", "src/**/*.css")
	if err != nil || out.Status != model.ExecOK {
		return out, err
	}
	if out.ExitCode != 0 && out.ExitCode != stylelintProblems {
		return failed(out, fmt.Sprintf("stylelint exited with %d: %s", out.ExitCode, firstLine(strings.TrimSpace(string(out.Stderr)))))
	}
	if err := parseStylelint(out.Stderr, func(file string) (string, bool) { return Rel(src, file), true }, "stylelint", "RG-02.C29", &out); err != nil {
		return failed(out, "stylelint gave no usable report: "+err.Error())
	}
	for _, f := range other {
		out.unanalyzed(f, 0, "needs the project's Stylelint syntax; run with --allow-exec to use the project's own Stylelint")
	}
	return out, nil
}

type stylelintFile struct {
	Source   string `json:"source"`
	Warnings []struct {
		Line     int    `json:"line"`
		Column   int    `json:"column"`
		EndLine  int    `json:"endLine"`
		Rule     string `json:"rule"`
		Severity string `json:"severity"`
		Text     string `json:"text"`
	} `json:"warnings"`
}

func parseStylelint(report []byte, owned func(file string) (string, bool), prefix, control string, out *Output) error {
	var files []stylelintFile
	if err := json.Unmarshal(report, &files); err != nil {
		return err
	}
	out.Raw = report
	for _, f := range files {
		rel, ok := owned(f.Source)
		if !ok {
			continue
		}
		for _, w := range f.Warnings {
			text := strings.TrimSpace(strings.TrimSuffix(w.Text, "("+w.Rule+")"))
			if w.Rule == stylelintSyntax {
				out.unanalyzed(rel, w.Line, firstLine(text))
				continue
			}
			severity := model.SeverityLow
			if w.Severity == "warning" {
				severity = model.SeverityInfo
			}
			out.Findings = append(out.Findings, RawFinding{
				RuleID: prefix + "." + w.Rule, Title: firstSentence(text), Description: text, Severity: severity, Confidence: model.ConfidenceHigh, Kind: model.KindDetected,
				Path: rel, Line: w.Line, EndLine: w.EndLine, Column: w.Column, ControlID: control, Recommendation: "Fix the style sheet; see https://stylelint.io/user-guide/rules/" + w.Rule + ".",
			})
		}
	}
	return nil
}

type stylelintProjectAdapter struct{}

var stylelintConfigs = []string{
	"stylelint.config.js", "stylelint.config.mjs", "stylelint.config.cjs", "stylelint.config.ts", "stylelint.config.mts", "stylelint.config.cts",
	".stylelintrc", ".stylelintrc.json", ".stylelintrc.yaml", ".stylelintrc.yml", ".stylelintrc.js", ".stylelintrc.mjs", ".stylelintrc.cjs",
}

func (stylelintProjectAdapter) Definition() Definition {
	return Definition{
		ID: "stylelint-project", Name: "Stylelint (project version)", Kind: "external", Binary: "node", Homepage: "https://stylelint.io",
		License: "MIT", Capabilities: []string{"css-lint"}, Platforms: allPlatforms,
		Install: []string{"install Node.js, then the npm dependencies of the project"}, Network: "none",
		Risk: RiskExecProject, Timeout: 10 * time.Minute, Status: StatusTested, OutputFormat: "json", OnError: "control marked ERROR", VersionArgs: []string{"--version"},
		Notes: "Requires --allow-exec: it runs the Stylelint found in the project's node_modules with the project's configuration, syntaxes and plugins, which are programs. The project's settings decide what is reported. The version shown is the version of Node.js.",
	}
}

func (stylelintProjectAdapter) Applicable(p model.ProjectProfile) (bool, string) {
	return stylelintAdapter{}.Applicable(p)
}

func (stylelintProjectAdapter) Run(ctx context.Context, rc RunContext) (Output, error) {
	if !rc.Permissions.ExecProject {
		return execRefused(), nil
	}
	var configured, missing []string
	for _, c := range rc.Profile.Components {
		if p := path.Clean(c.Path); c.Ecosystem == "npm" && !isIgnoredPath(p) && !slices.Contains(configured, p) && anyFile(filepath.Join(rc.Root, filepath.FromSlash(p)), stylelintConfigs) {
			configured = append(configured, p)
		}
	}
	combined := Output{Status: model.ExecOK}
	ran := false
	for _, pkg := range configured {
		dir := filepath.Join(rc.Root, filepath.FromSlash(pkg))
		script := nodeScript(rc.Root, dir, "stylelint/bin/stylelint.mjs")
		if script == "" {
			missing = append(missing, pkg)
			continue
		}
		ran = true
		out, err := run(ctx, rc, dir, nil, script, "--formatter", "json", "--allow-empty-input", "--no-color", "**/*.{css,scss,sass,less}")
		if err != nil || out.Status != model.ExecOK {
			return out, err
		}
		owned := func(file string) (string, bool) {
			rel := Rel(rc.Root, file)
			return rel, closestDir(configured, rel) == pkg && !isIgnoredPath(rel)
		}
		if out.ExitCode != 0 && out.ExitCode != stylelintProblems || parseStylelint(out.Stderr, owned, "stylelint-project", "RG-02.C30", &out) != nil {
			return failed(out, fmt.Sprintf("stylelint in %s exited with %d: %s", pkg, out.ExitCode, firstLine(strings.TrimSpace(string(out.Stderr)))))
		}
		combined.Command = out.Command
		combined.Raw = append(append(combined.Raw, out.Raw...), '\n')
		combined.Findings = append(combined.Findings, out.Findings...)
		combined.Unanalyzed = append(combined.Unanalyzed, out.Unanalyzed...)
	}
	if !ran {
		return Output{Status: model.ExecNoInput, Reason: "no Stylelint configuration with Stylelint installed in node_modules"}, nil
	}
	if len(missing) > 0 {
		return failed(combined, "Stylelint is configured but not installed in "+strings.Join(missing, ", "))
	}
	return combined, nil
}
