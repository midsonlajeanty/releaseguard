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
	home := t.TempDir()
	t.Setenv("HOME", home)

	res := Resolve(context.Background(), Definition{ID: "fakescan", Binary: "fakescan", VersionArgs: []string{"--version"}})
	if res.Path != real || res.Version != "2.0.0" {
		t.Fatalf("the shim must be resolved to the installed binary: %+v", res)
	}
	got, _ := os.ReadFile(log)
	if strings.TrimSpace(string(got)) != home {
		t.Fatalf("mise which must run from the home directory, not from a project or the shared temp directory: %s", got)
	}
}

func TestResolveSkipsAMiseShimWithNoGlobalVersion(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell script shim")
	}
	dir := t.TempDir()
	shims := filepath.Join(dir, "mise", "shims")
	other := filepath.Join(dir, "local", "bin")
	for _, d := range []string{shims, other} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write := func(p, body string) {
		if err := os.WriteFile(p, []byte("#!/bin/sh\n"+body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(shims, "fakescan"), "echo 'fakescan 1.0.0'\n")
	write(filepath.Join(shims, "mise"), "exit 1\n")
	write(filepath.Join(other, "fakescan"), "echo 'fakescan 3.0.0'\n")
	t.Setenv("PATH", shims+string(os.PathListSeparator)+other+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("HOME", t.TempDir())

	res := Resolve(context.Background(), Definition{ID: "fakescan", Binary: "fakescan", VersionArgs: []string{"--version"}})
	if !res.Found || res.Path != filepath.Join(other, "fakescan") || res.Version != "3.0.0" {
		t.Fatalf("a shim with no global version must give way to the next binary on PATH: %+v", res)
	}
}

func TestUnshimmedToolFindsItsOwnHelpersBeforeTheShims(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell script shim")
	}
	dir := t.TempDir()
	shims := filepath.Join(dir, "mise", "shims")
	installed := filepath.Join(dir, "mise", "installs", "fakescan", "1.0.0", "bin")
	for _, d := range []string{shims, installed} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write := func(p, body string) {
		if err := os.WriteFile(p, []byte("#!/bin/sh\n"+body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(shims, "fakehelper"), "echo 'mise ERROR not a valid shim' >&2\nexit 1\n")
	write(filepath.Join(installed, "fakehelper"), "echo 'fakescan 1.0.0'\n")
	real := filepath.Join(installed, "fakescan")
	write(real, "exec fakehelper\n")
	t.Setenv("PATH", shims+string(os.PathListSeparator)+os.Getenv("PATH"))

	out, err := run(context.Background(), RunContext{Binary: real, Timeout: 10 * time.Second}, dir, nil)
	if err != nil || out.ExitCode != 0 || !strings.Contains(string(out.Raw), "fakescan 1.0.0") {
		t.Fatalf("an unshimmed tool must find the helpers installed next to it, not the mise shims: %+v %v", out, err)
	}
}
