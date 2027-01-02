package tools

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestTrivyIgnoresATrivyYAMLInTheProject(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell script tool")
	}
	dir, root := t.TempDir(), t.TempDir()
	log := filepath.Join(dir, "log")
	bin := filepath.Join(dir, "trivy")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\npwd > "+log+"\necho \"$@\" >> "+log+"\necho '{}'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"trivy.yaml", ".trivyignore"} {
		if err := os.WriteFile(filepath.Join(root, f), []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	rc := RunContext{Root: root, Binary: bin, TempDir: t.TempDir(), Timeout: 10 * time.Second}
	if _, err := (trivyAdapter{}).Run(context.Background(), rc); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(log)
	lines := strings.SplitN(string(got), "\n", 2)
	if realRoot, _ := filepath.EvalSymlinks(root); lines[0] == realRoot || lines[0] == root {
		t.Fatal("trivy must not run in the project, where a trivy.yaml can skip files without being listed")
	}
	if !strings.Contains(lines[1], "--ignorefile "+filepath.Join(root, ".trivyignore")) {
		t.Fatalf("the listed .trivyignore must still apply: %s", lines[1])
	}
}
