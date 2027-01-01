package tools

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestResolveRejectsMiseShimWithoutVersion(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell script shim")
	}
	dir := t.TempDir()
	shim := "#!/bin/sh\necho 'mise ERROR No version is set for shim: fakescan' >&2\necho 'mise use -g fakescan@1.150.0' >&2\nexit 1\n"
	if err := os.WriteFile(filepath.Join(dir, "fakescan"), []byte(shim), 0o755); err != nil {
		t.Fatal(err)
	}
	res := Resolve(context.Background(), Definition{ID: "fakescan", Binary: "fakescan", VersionArgs: []string{"--version"}}, dir)
	if res.Found || res.Version != "" || !strings.Contains(res.Problem, "mise use -g fakescan") {
		t.Fatalf("a mise shim without a version must not count as installed: %+v", res)
	}
}

func TestResolveRunsTheBinaryBehindAMiseShim(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell script shim")
	}
	dir := t.TempDir()
	shims := filepath.Join(dir, "mise", "shims")
	realDir := filepath.Join(dir, "installs")
	bin := filepath.Join(dir, "bin")
	log := filepath.Join(dir, "cwd.log")
	for _, d := range []string{shims, realDir, bin} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write := func(p, body string) {
		if err := os.WriteFile(p, []byte("#!/bin/sh\n"+body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	real := filepath.Join(realDir, "fakescan")
	write(filepath.Join(shims, "fakescan"), "echo 'fakescan 1.0.0'\n")
	write(real, "echo 'fakescan 2.0.0'\n")
	write(filepath.Join(bin, "mise"), "pwd > "+log+"\necho "+real+"\n")
	t.Setenv("PATH", shims+string(os.PathListSeparator)+bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	res := Resolve(context.Background(), Definition{ID: "fakescan", Binary: "fakescan", VersionArgs: []string{"--version"}})
	if res.Path != real || res.Version != "2.0.0" {
		t.Fatalf("the shim must be resolved to the installed binary: %+v", res)
	}
	cwd, _ := os.Getwd()
	got, _ := os.ReadFile(log)
	if strings.TrimSpace(string(got)) == cwd {
		t.Fatal("mise which must not run from the working directory, where a project could pick the version")
	}
}
