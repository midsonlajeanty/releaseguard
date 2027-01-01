package manifests

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/midsonlajeanty/releaseguard/internal/version"
	"go.yaml.in/yaml/v3"
)

const root = "../.."

type manifest struct {
	Name       string          `json:"name"`
	Version    string          `json:"version"`
	Skills     string          `json:"skills"`
	Agents     string          `json:"agents"`
	Rules      string          `json:"rules"`
	MCPServers json.RawMessage `json:"mcpServers"`
	Icon       string          `json:"icon"`
	Logo       string          `json:"logo"`
	Interface  struct {
		Logo string `json:"logo"`
	} `json:"interface"`
}

func load(t *testing.T, rel string) manifest {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		t.Fatal(err)
	}
	var m manifest
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("%s: %v", rel, err)
	}
	return m
}

func mustExist(t *testing.T, owner, rel string) {
	t.Helper()
	if rel == "" {
		return
	}
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(strings.TrimPrefix(rel, "./")))); err != nil {
		t.Errorf("%s references missing path %s", owner, rel)
	}
}

func TestPluginManifestsAgree(t *testing.T) {
	want := strings.TrimSuffix(version.Version, "-dev")
	for _, rel := range []string{"plugin.json", ".claude-plugin/plugin.json", ".codex-plugin/plugin.json", ".cursor-plugin/plugin.json", "gemini-extension.json"} {
		m := load(t, rel)
		if m.Name != "releaseguard" {
			t.Errorf("%s: name %q", rel, m.Name)
		}
		if m.Version != want {
			t.Errorf("%s: version %q, binary is %q", rel, m.Version, want)
		}
		var mcpPath string
		_ = json.Unmarshal(m.MCPServers, &mcpPath)
		for _, p := range []string{m.Skills, m.Agents, m.Rules, mcpPath, m.Icon, m.Logo, m.Interface.Logo} {
			mustExist(t, rel, p)
		}
	}
}

func TestMCPConfigsStartTheServer(t *testing.T) {
	for _, rel := range []string{".mcp.json", "mcp.json"} {
		data, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			t.Fatal(err)
		}
		var doc struct {
			MCPServers map[string]struct {
				Command string   `json:"command"`
				Args    []string `json:"args"`
			} `json:"mcpServers"`
		}
		if err := json.Unmarshal(data, &doc); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		s, ok := doc.MCPServers["releaseguard"]
		if !ok || s.Command != "releaseguard" || len(s.Args) != 1 || s.Args[0] != "mcp" {
			t.Errorf("%s must run `releaseguard mcp`, got %+v", rel, s)
		}
	}
}

func TestMarketplacesPointAtRoot(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(root, ".agents/plugins/marketplace.json"))
	if err != nil {
		t.Fatal(err)
	}
	var codex struct {
		Plugins []struct {
			Name   string `json:"name"`
			Source struct {
				Source string `json:"source"`
				Path   string `json:"path"`
			} `json:"source"`
		} `json:"plugins"`
	}
	if err := json.Unmarshal(data, &codex); err != nil {
		t.Fatal(err)
	}
	if len(codex.Plugins) != 1 || codex.Plugins[0].Source.Path != "./" || codex.Plugins[0].Name != "releaseguard" {
		t.Fatalf("unexpected Codex marketplace: %+v", codex)
	}
}

func TestSkillsAreDiscoverable(t *testing.T) {
	dirs, err := os.ReadDir(filepath.Join(root, "skills"))
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range dirs {
		data, err := os.ReadFile(filepath.Join(root, "skills", d.Name(), "SKILL.md"))
		if err != nil {
			t.Errorf("skills/%s has no SKILL.md", d.Name())
			continue
		}
		if !strings.HasPrefix(string(data), "---\nname: "+d.Name()+"\n") {
			t.Errorf("skills/%s/SKILL.md must start with name: %s", d.Name(), d.Name())
		}
	}
}

func TestActionStatusScript(t *testing.T) {
	for _, tool := range []string{"bash", "jq"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(tool + " not installed")
		}
	}
	if out, err := exec.Command("bash", filepath.Join(root, "ci", "github", "status_test.sh")).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}

func TestOnlyPublishingJobsCanWriteContents(t *testing.T) {
	want := map[string]bool{
		"release-please.yml/release-please": true,
		"release-please.yml/release":        true,
		"release.yml/goreleaser":            true,
		"badges.yml/publish":                true,
	}
	files, err := filepath.Glob(filepath.Join(root, ".github/workflows/*.yml"))
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var wf struct {
			Jobs map[string]struct {
				Permissions map[string]string `yaml:"permissions"`
			} `yaml:"jobs"`
		}
		if err := yaml.Unmarshal(data, &wf); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for name, job := range wf.Jobs {
			if job.Permissions["contents"] == "write" {
				got[filepath.Base(f)+"/"+name] = true
			}
		}
	}
	for k := range got {
		if !want[k] {
			t.Errorf("%s must not hold contents: write", k)
		}
	}
	for k := range want {
		if !got[k] {
			t.Errorf("%s should hold contents: write", k)
		}
	}
}

func TestReleasePleaseOpensNoPullRequestInTheReleaseRun(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(root, ".github/workflows/release-please.yml"))
	if err != nil {
		t.Fatal(err)
	}
	var wf struct {
		Jobs map[string]struct {
			Steps []struct {
				ID   string            `yaml:"id"`
				If   string            `yaml:"if"`
				With map[string]string `yaml:"with"`
			} `yaml:"steps"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal(data, &wf); err != nil {
		t.Fatal(err)
	}
	steps := wf.Jobs["release-please"].Steps
	if len(steps) != 2 || steps[0].ID != "release" || steps[0].With["skip-github-pull-request"] != "true" ||
		steps[1].With["skip-github-release"] != "true" || !strings.Contains(steps[1].If, "steps.release.outputs.release_created != 'true'") {
		t.Fatalf("the draft release has no tag yet, so a pull request computed in the same run spans the whole history: %+v", steps)
	}
}
