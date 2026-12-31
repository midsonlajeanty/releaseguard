package discovery

import (
	"encoding/json"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"
)

var (
	tomlMembers = regexp.MustCompile(`(?m)^\s*members\s*=\s*\[([^\]]*)\]`)
	tomlString  = regexp.MustCompile(`"([^"]*)"|'([^']*)'`)
)

// inWorkspace reports whether the package in dir is a declared member of the workspace whose lockfile lf sits in the ancestor at.
func (d *discoverer) inWorkspace(at, dir, lf string) bool {
	rel := dir
	if at != "." {
		rel = strings.TrimPrefix(dir, at+"/")
	}
	read := func(name string) []byte { return readSmall(filepath.Join(d.root, filepath.FromSlash(at), name)) }
	member := false
	for _, p := range workspaceMembers(lf, read) {
		pattern, negated := strings.CutPrefix(p, "!")
		if !matchMember(path.Clean(strings.TrimPrefix(pattern, "./")), rel) {
			continue
		}
		if negated {
			return false
		}
		member = true
	}
	return member
}

func workspaceMembers(lf string, read func(string) []byte) []string {
	switch lf {
	case "pnpm-lock.yaml":
		var w struct {
			Packages []string `yaml:"packages"`
		}
		_ = yaml.Unmarshal(read("pnpm-workspace.yaml"), &w)
		return w.Packages
	case "deno.lock":
		var w struct {
			Workspace []string `json:"workspace"`
		}
		_ = json.Unmarshal(read("deno.json"), &w)
		return w.Workspace
	case "Cargo.lock":
		return tomlArray(read("Cargo.toml"), "[workspace]")
	case "uv.lock":
		return tomlArray(read("pyproject.toml"), "[tool.uv.workspace]")
	}
	var pkg struct {
		Workspaces json.RawMessage `json:"workspaces"`
	}
	if json.Unmarshal(read("package.json"), &pkg) != nil || len(pkg.Workspaces) == 0 {
		return nil
	}
	var list []string
	if json.Unmarshal(pkg.Workspaces, &list) == nil {
		return list
	}
	var obj struct {
		Packages []string `json:"packages"`
	}
	_ = json.Unmarshal(pkg.Workspaces, &obj)
	return obj.Packages
}

func tomlArray(b []byte, header string) []string {
	_, section, ok := strings.Cut(string(b), "\n"+header)
	if !ok {
		if !strings.HasPrefix(string(b), header) {
			return nil
		}
		section = strings.TrimPrefix(string(b), header)
	}
	if end := strings.Index(section, "\n["); end >= 0 {
		section = section[:end]
	}
	m := tomlMembers.FindStringSubmatch(section)
	if m == nil {
		return nil
	}
	var out []string
	for _, s := range tomlString.FindAllStringSubmatch(m[1], -1) {
		out = append(out, s[1]+s[2])
	}
	return out
}

func matchMember(pattern, rel string) bool {
	if prefix, ok := strings.CutSuffix(pattern, "/**"); ok {
		return rel == prefix || strings.HasPrefix(rel, prefix+"/") || prefix == "."
	}
	ok, _ := path.Match(pattern, rel)
	return ok
}
