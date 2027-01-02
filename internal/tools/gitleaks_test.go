package tools

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/midsonlajeanty/releaseguard/internal/model"
)

func fakeGitleaks(t *testing.T, stderr string) (string, string) {
	t.Helper()
	dir := t.TempDir()
	args := filepath.Join(dir, "args")
	bin := filepath.Join(dir, "gitleaks")
	script := "#!/bin/sh\necho \"$@\" > " + args + "\nwhile [ $# -gt 0 ]; do [ \"$1\" = --report-path ] && echo '[]' > \"$2\"; shift; done\n"
	if stderr != "" {
		script += "echo '" + stderr + "' >&2\n"
	}
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin, args
}

func TestRepositoryConfigCannotTurnOnGitleaksHistoryAlone(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell script tool")
	}
	for _, allow := range []bool{false, true} {
		bin, args := fakeGitleaks(t, "")
		rc := RunContext{Root: t.TempDir(), Binary: bin, TempDir: t.TempDir(), Timeout: 10 * time.Second,
			Options: Options{GitleaksHistory: true}, Permissions: model.Permissions{ExecProject: allow}}
		if _, err := (gitleaksAdapter{}).Run(context.Background(), rc); err != nil {
			t.Fatal(err)
		}
		got, _ := os.ReadFile(args)
		if history := strings.HasPrefix(string(got), "git "); history != allow {
			t.Fatalf("history mode runs git in the audited repository, which its .git config can turn into a command: it needs --allow-exec (allow=%v, args %q)", allow, got)
		}
	}
}

func TestGitleaksHistoryWithErrorsIsNotClean(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell script tool")
	}
	bin, _ := fakeGitleaks(t, "ERR failed to scan commit")
	rc := RunContext{Root: t.TempDir(), Binary: bin, TempDir: t.TempDir(), Timeout: 10 * time.Second,
		Options: Options{GitleaksHistory: true}, Permissions: model.Permissions{ExecProject: true}}
	out, err := (gitleaksAdapter{}).Run(context.Background(), rc)
	if err != nil || out.Status != model.ExecFailed {
		t.Fatalf("a history scan that logged errors must not count as clean: %+v %v", out, err)
	}
}

func TestGitleaksFindingsInTheWorkingTreeAreFingerprintedByTheirLine(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell script tool")
	}
	dir, root := t.TempDir(), t.TempDir()
	report := `[{"RuleID":"generic-api-key","File":"` + filepath.Join(root, "settings.py") + `","StartLine":3,"Commit":""}]`
	bin := filepath.Join(dir, "gitleaks")
	script := "#!/bin/sh\nwhile [ $# -gt 0 ]; do [ \"$1\" = --report-path ] && echo '" + report + "' > \"$2\"; shift; done\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	out, err := (gitleaksAdapter{}).Run(context.Background(), RunContext{Root: root, Binary: bin, TempDir: t.TempDir(), Timeout: 10 * time.Second})
	if err != nil || len(out.Findings) != 1 {
		t.Fatalf("%+v %v", out, err)
	}
	if fp := out.Findings[0].Fingerprint; fp != "" {
		t.Fatalf("a fingerprint of file and rule only moves an exception to another secret of the same file: %q", fp)
	}
}
