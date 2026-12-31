package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/midsonlajeanty/releaseguard/internal/model"
)

func TestAppendExceptionKeepsTheOwnersFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	original := "version: 1\n# keep this comment\nprofile: production\n"
	if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	e := model.RiskAcceptance{ID: "RGF-1", Fingerprint: "semgrep:abcdef123456", Justification: "Static HTML, no Django.", Owner: "web-team", Expires: "2099-01-31", FalsePositive: true}
	if err := AppendException(path, e); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	cfg, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "# keep this comment") || cfg.Profile != "production" || len(cfg.Exceptions) != 1 || cfg.Exceptions[0] != e {
		t.Fatalf("unexpected file:\n%s", data)
	}
	if err := AppendException(path, e); err == nil {
		t.Fatal("a second exception with the same id must be refused")
	}
	missing := filepath.Join(t.TempDir(), FileName)
	if err := AppendException(missing, e); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(missing); !strings.HasPrefix(string(data), "version: 1\n") {
		t.Fatalf("new file:\n%s", data)
	}
}
