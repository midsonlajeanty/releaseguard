package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/midsonlajeanty/releaseguard/internal/discovery"
	"github.com/midsonlajeanty/releaseguard/internal/execx"
	"github.com/midsonlajeanty/releaseguard/internal/model"
)

type vnuAdapter struct{}

const vnuHead = 1024

var (
	vnuDocument = regexp.MustCompile(`(?i)<!doctype\s+html|<html[\s>]`)
	vnuTemplate = regexp.MustCompile(`\{\{|\{%|<\?php|<%|@(if|foreach|extends|section)\b`)
)

func (vnuAdapter) Definition() Definition {
	return Definition{
		ID: "vnu", Name: "Nu Html Checker", Kind: "external", Binary: "vnu", Homepage: "https://validator.github.io/validator/",
		License: "MIT", Capabilities: []string{"html-validation"}, Platforms: allPlatforms,
		Install: []string{"npm install -g vnu-jar, and Java 11 or later"}, Network: "none",
		Risk: RiskPassive, Timeout: 5 * time.Minute, Status: StatusTested, OutputFormat: "json", OnError: "control marked ERROR",
		Notes: "Runs the vnu.jar of the vnu-jar package with the Java on the PATH, never the npm wrapper, which can download a Java runtime. Checks a copy of the complete HTML documents of the project (a doctype or an html element near the start); fragments such as component templates are not documents and are left out. Documents with template syntax ({{ }}, {% %}, PHP, Blade, ERB) are listed as not analyzed. Errors only, warnings are ignored.",
	}
}

func (vnuAdapter) Applicable(p model.ProjectProfile) (bool, string) {
	for _, l := range p.Languages {
		if l.Name == "HTML" {
			return true, ""
		}
	}
	return false, "no HTML files"
}

func (vnuAdapter) Run(ctx context.Context, rc RunContext) (Output, error) {
	jar, err := vnuJar(rc.Binary)
	if err != nil {
		return Output{Status: model.ExecMissing, Reason: err.Error()}, nil
	}
	java, ok := execx.LookPath("java")
	if !ok {
		return Output{Status: model.ExecMissing, Reason: "Java 11 or later is needed to run the Nu Html Checker"}, nil
	}
	var documents []string
	var skipped []model.FileIssue
	for _, f := range rc.Profile.FilesOf(discovery.GroupHTML) {
		if ext := strings.ToLower(path.Ext(f)); isIgnoredPath(f) || ext != ".html" && ext != ".htm" {
			continue
		}
		data, err := readHead(filepath.Join(rc.Root, filepath.FromSlash(f)))
		switch {
		case err != nil:
			skipped = append(skipped, model.FileIssue{Path: f, Reason: "could not be read: " + err.Error()})
		case !vnuDocument.Match(data[:min(len(data), vnuHead)]):
		case vnuTemplate.Match(data):
			skipped = append(skipped, model.FileIssue{Path: f, Reason: "contains template syntax: the checker would judge the template, not the page it produces"})
		default:
			documents = append(documents, f)
		}
	}
	if len(documents) == 0 {
		return Output{Status: model.ExecNoInput, Reason: "no complete HTML document without template syntax", Unanalyzed: skipped}, nil
	}
	src := filepath.Join(rc.TempDir, "src")
	if err := mirror(rc.Root, src, documents); err != nil {
		return Output{}, err
	}
	args := append([]string{"-jar", jar, "--format", "json", "--exit-zero-always", "--errors-only"}, abs(src, documents)...)
	res, err := execx.Run(ctx, execx.Command{Path: java, Args: args, Dir: rc.TempDir, Timeout: rc.Timeout, MaxOutput: 64 << 20})
	out := Output{Command: append([]string{"java", "-jar", "vnu.jar"}, args[2:6]...), ExitCode: res.ExitCode, Stderr: res.Stderr, Status: model.ExecOK, Unanalyzed: skipped}
	if err != nil {
		return out, err
	}
	switch {
	case res.TimedOut:
		out.Status, out.Reason = model.ExecTimeout, fmt.Sprintf("timed out after %s", rc.Timeout)
		return out, nil
	case res.Canceled:
		out.Status, out.Reason = model.ExecCanceled, "canceled"
		return out, nil
	}
	var report struct {
		Messages []struct {
			Type      string `json:"type"`
			SubType   string `json:"subType"`
			URL       string `json:"url"`
			Line      int    `json:"lastLine"`
			FirstLine int    `json:"firstLine"`
			Column    int    `json:"firstColumn"`
			Message   string `json:"message"`
		} `json:"messages"`
	}
	if res.ExitCode != 0 || json.Unmarshal(res.Stderr, &report) != nil {
		return failed(out, fmt.Sprintf("the Nu Html Checker exited with %d: %s", res.ExitCode, firstLine(strings.TrimSpace(string(res.Stderr)))))
	}
	out.Raw, out.Stderr = res.Stderr, nil
	for _, m := range report.Messages {
		file := m.URL
		if u, err := url.Parse(m.URL); err == nil && u.Scheme == "file" {
			file = filepath.FromSlash(u.Path)
		}
		rel := Rel(src, file)
		if m.Type == "non-document-error" {
			out.unanalyzed(rel, 0, firstLine(m.Message))
			continue
		}
		if m.Type != "error" {
			continue
		}
		line := m.Line
		if m.FirstLine > 0 {
			line = m.FirstLine
		}
		out.Findings = append(out.Findings, RawFinding{
			RuleID: "vnu.error", Title: firstSentence(m.Message), Description: m.Message, Severity: model.SeverityLow, Confidence: model.ConfidenceHigh, Kind: model.KindDetected,
			Path: rel, Line: line, Column: m.Column, ControlID: "RG-02.C31", Recommendation: "Fix the markup so browsers and assistive technologies read the same document.",
		})
	}
	return out, nil
}

// vnuJar finds the jar next to the npm wrapper without running the wrapper.
func vnuJar(binary string) (string, error) {
	script, err := filepath.EvalSymlinks(binary)
	if err != nil {
		return "", err
	}
	// Some package managers and Windows write node_modules/.bin entries as shell shims, not links.
	for _, pkg := range []string{filepath.Dir(script), filepath.Join(filepath.Dir(script), "..", "vnu-jar")} {
		var manifest struct {
			Name string `json:"name"`
		}
		data, err := os.ReadFile(filepath.Join(pkg, "package.json")) //nolint:gosec // package directory of the resolved vnu binary
		if err != nil || json.Unmarshal(data, &manifest) != nil || manifest.Name != "vnu-jar" {
			continue
		}
		jar := filepath.Join(pkg, "build", "dist", "vnu.jar")
		if fi, err := os.Stat(jar); err != nil || !fi.Mode().IsRegular() {
			return "", fmt.Errorf("vnu.jar not found next to %s", script)
		}
		return filepath.Clean(jar), nil
	}
	return "", fmt.Errorf("%s is not the vnu command of the vnu-jar package", binary)
}

func readHead(p string) ([]byte, error) {
	f, err := os.Open(p) //nolint:gosec // file listed by discovery inside the project
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, 1<<20))
}
