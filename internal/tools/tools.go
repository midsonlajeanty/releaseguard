package tools

import (
	"context"
	"debug/buildinfo"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/midsonlajeanty/releaseguard/internal/execx"
	"github.com/midsonlajeanty/releaseguard/internal/model"
)

type Status string

const (
	StatusTested       Status = "tested"
	StatusImplemented  Status = "implemented"
	StatusExperimental Status = "experimental"
	StatusPlanned      Status = "planned"
)

type Risk string

const (
	RiskPassive      Risk = "passive"
	RiskLoadsProject Risk = "loads-project-config"
	RiskExecProject  Risk = "executes-project-code"
	RiskActive       Risk = "active-network-testing"
)

type Definition struct {
	ID           string        `json:"id"`
	Name         string        `json:"name"`
	Kind         string        `json:"kind"`
	Homepage     string        `json:"homepage,omitempty"`
	License      string        `json:"license"`
	Capabilities []string      `json:"capabilities"`
	Platforms    []string      `json:"platforms"`
	Install      []string      `json:"install,omitempty"`
	Network      string        `json:"network"`
	Risk         Risk          `json:"risk"`
	Timeout      time.Duration `json:"timeout_ns"`
	Status       Status        `json:"adapter_status"`
	OutputFormat string        `json:"output_format"`
	OnError      string        `json:"on_error"`
	MinVersion   string        `json:"min_version,omitempty"`
	Notes        string        `json:"notes,omitempty"`
	Binary       string        `json:"binary,omitempty"`
	VersionArgs  []string      `json:"-"`

	VersionFromBuildInfo bool `json:"-"`
}

type RawFinding struct {
	RuleID         string
	Title          string
	Description    string
	Severity       model.Severity
	Confidence     model.Confidence
	Kind           model.FindingKind
	Path           string
	Line           int
	EndLine        int
	Column         int
	Snippet        string
	CWE            []string
	References     []model.Reference
	Recommendation string
	AuditID        string
	ControlID      string
	Related        []string
	Fingerprint    string
}

type Output struct {
	Command  []string
	ExitCode int
	Raw      []byte
	Stderr   []byte
	Findings []RawFinding
	Status   model.ExecStatus
	Reason   string
	Attest   map[string]model.State

	Unanalyzed []model.FileIssue
	// Attachments are stored unredacted next to the evidence, for images that redaction would corrupt.
	Attachments []Attachment
}

type Attachment struct {
	Name string
	Data []byte
}

// BaselineFile is an attachment of the baseline run, with the digest its sealed run recorded.
type BaselineFile struct {
	Tool, Name, Path, SHA256 string
}

type RunContext struct {
	Root        string
	Profile     model.ProjectProfile
	Binary      string
	Version     string
	Permissions model.Permissions
	Timeout     time.Duration
	Exclude     []string
	TempDir     string
	Options     Options
	interrupt   bool
}

type Options struct {
	SemgrepRulesets []string
	GitleaksHistory bool
	Release         ReleaseFiles
	GitHubRepo      string
	Coverage        []string
	Image           string
	TestCommand     []string
	Targets         []string
	MaxRequests     int
	Baseline        []BaselineFile
}

func (rc RunContext) Offline() bool { return rc.Permissions.Network != model.NetworkMetadata }

type Adapter interface {
	Definition() Definition
	Applicable(p model.ProjectProfile) (bool, string)
	Run(ctx context.Context, rc RunContext) (Output, error)
}

type Registry struct {
	adapters map[string]Adapter
	order    []string
}

func NewRegistry(adapters ...Adapter) *Registry {
	r := &Registry{adapters: map[string]Adapter{}}
	for _, a := range adapters {
		id := a.Definition().ID
		if _, dup := r.adapters[id]; dup {
			panic("duplicate tool adapter " + id)
		}
		r.adapters[id] = a
		r.order = append(r.order, id)
	}
	sort.Strings(r.order)
	return r
}

func (r *Registry) Get(id string) (Adapter, bool) {
	a, ok := r.adapters[id]
	return a, ok
}

func (r *Registry) All() []Adapter {
	out := make([]Adapter, 0, len(r.order))
	for _, id := range r.order {
		out = append(out, r.adapters[id])
	}
	return out
}

type Resolution struct {
	Path    string
	Version string
	Found   bool
	Managed bool
	Problem string
}

func Resolve(ctx context.Context, def Definition, managedDirs ...string) Resolution {
	if def.Kind == "native" {
		return Resolution{Found: true, Version: "builtin"}
	}
	p, ok := execx.LookPath(def.Binary, managedDirs...)
	if !ok {
		return Resolution{}
	}
	if miseShim(p) {
		real, err := unshim(ctx, def.Binary)
		if err != nil {
			return Resolution{Path: p, Problem: err.Error()}
		}
		p = real
	}
	res := Resolution{Path: p, Found: true}
	for _, d := range managedDirs {
		if strings.HasPrefix(p, d) {
			res.Managed = true
		}
	}
	if def.VersionFromBuildInfo {
		if info, err := buildinfo.ReadFile(p); err == nil {
			res.Version = strings.TrimPrefix(info.Main.Version, "v")
		}
	}
	if len(def.VersionArgs) > 0 {
		out, err := execx.Run(ctx, execx.Command{Path: p, Args: def.VersionArgs, Timeout: 30 * time.Second, MaxOutput: 1 << 16})
		text := string(out.Stdout) + string(out.Stderr)
		// mise prints installable versions in this error, which would read as the tool's version.
		if strings.Contains(text, "No version is set for shim") {
			return Resolution{Path: p, Problem: "mise shim with no version selected: run mise use -g " + def.Binary + "@<version>"}
		}
		if err == nil && !out.TimedOut {
			res.Version = parseVersion(text)
		}
		if res.Version == "" && (err != nil || out.ExitCode != 0) {
			res.Found = false
		}
	}
	return res
}

func miseShim(p string) bool {
	return filepath.Base(filepath.Dir(p)) == "shims" && strings.Contains(filepath.ToSlash(p), "/mise/")
}

// A shim picks the version from the mise config of its working directory, so it is resolved from a neutral one: the audited repository must not choose the scanner.
func unshim(ctx context.Context, binary string) (string, error) {
	mise, ok := execx.LookPath("mise")
	if !ok {
		return "", fmt.Errorf("%s is a mise shim but mise is not on PATH", binary)
	}
	out, err := execx.Run(ctx, execx.Command{Path: mise, Args: []string{"which", binary}, Dir: os.TempDir(), Timeout: 30 * time.Second, MaxOutput: 1 << 16})
	real := strings.TrimSpace(string(out.Stdout))
	if err != nil || out.ExitCode != 0 || !filepath.IsAbs(real) {
		return "", fmt.Errorf("mise shim with no global version: run mise use -g %s@<version>", binary)
	}
	return real, nil
}

var versionPattern = regexp.MustCompile(`\d+\.\d+(?:\.\d+)?(?:[-+][0-9A-Za-z.\-]+)?`)

func parseVersion(s string) string {
	return versionPattern.FindString(s)
}

func run(ctx context.Context, rc RunContext, dir string, env map[string]string, args ...string) (Output, error) {
	cmd := execx.Command{Path: rc.Binary, Args: args, Dir: dir, Env: env, Timeout: rc.Timeout, Interrupt: rc.interrupt}
	res, err := execx.Run(ctx, cmd)
	out := Output{Command: append([]string{filepath.Base(rc.Binary)}, args...), ExitCode: res.ExitCode, Raw: res.Stdout, Stderr: res.Stderr}
	if err != nil {
		return out, err
	}
	switch {
	case res.TimedOut:
		out.Status, out.Reason = model.ExecTimeout, fmt.Sprintf("timed out after %s", rc.Timeout)
	case res.Canceled:
		out.Status, out.Reason = model.ExecCanceled, "canceled"
	case res.Truncated:
		out.Status, out.Reason = model.ExecFailed, "output exceeded the size limit"
	default:
		out.Status = model.ExecOK
	}
	if out.Status == model.ExecOK && len(res.Stderr) > 0 {
		out.Reason = firstLine(string(res.Stderr))
	}
	return out, nil
}

func (o *Output) unanalyzed(rel string, line int, reason string) {
	o.Unanalyzed = append(o.Unanalyzed, model.FileIssue{Path: rel, Line: line, Reason: reason})
}

func OSVCacheDir() string { return cacheDir("osv") }

func cacheDir(name string) string {
	if d := os.Getenv("RELEASEGUARD_CACHE_DIR"); d != "" {
		return filepath.Join(d, name)
	}
	d, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(d, "releaseguard", name)
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	if len(s) > 300 {
		s = s[:300]
	}
	return s
}

func failed(out Output, reason string) (Output, error) {
	out.Status = model.ExecFailed
	out.Reason = reason
	return out, nil
}

func Rel(root, p string) string {
	if p == "" {
		return ""
	}
	if !filepath.IsAbs(p) {
		p = filepath.Join(root, p)
	}
	r, err := filepath.Rel(root, p)
	if err != nil || strings.HasPrefix(r, "..") {
		return filepath.ToSlash(p)
	}
	return filepath.ToSlash(r)
}
