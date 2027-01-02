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
	want, _ := filepath.EvalSymlinks(home)
	if strings.TrimSpace(string(got)) != want {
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

func TestLinkedToolFindsTheHelpersNextToItsTarget(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell script shim")
	}
	dir := t.TempDir()
	shims := filepath.Join(dir, "mise", "shims")
	venv := filepath.Join(dir, "venv", "bin")
	local := filepath.Join(dir, "local", "bin")
	for _, d := range []string{shims, venv, local} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write := func(p, body string) {
		if err := os.WriteFile(p, []byte("#!/bin/sh\n"+body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(shims, "fakehelper"), "echo 'mise ERROR fakehelper is not a valid shim'\necho 'Version: 2026.11.14'\nexit 1\n")
	write(filepath.Join(venv, "fakehelper"), "echo 'fakescan 1.190.0'\n")
	write(filepath.Join(venv, "fakescan"), "exec fakehelper \"$@\"\n")
	link := filepath.Join(local, "fakescan")
	if err := os.Symlink(filepath.Join(venv, "fakescan"), link); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", shims+string(os.PathListSeparator)+local+string(os.PathListSeparator)+os.Getenv("PATH"))

	res := Resolve(context.Background(), Definition{ID: "fakescan", Binary: "fakescan", VersionArgs: []string{"--version"}})
	if !res.Found || res.Version != "1.190.0" {
		t.Fatalf("a linked tool must probe its version with the helpers next to its target: %+v", res)
	}
	out, err := run(context.Background(), RunContext{Binary: link, Timeout: 10 * time.Second}, dir, nil)
	if err != nil || out.ExitCode != 0 || !strings.Contains(string(out.Raw), "1.190.0") {
		t.Fatalf("a linked tool must run with the helpers next to its target: %+v %v", out, err)
	}
}

func TestResolveRejectsAVersionPrintedByAMiseError(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell script shim")
	}
	dir := t.TempDir()
	body := "#!/bin/sh\necho 'mise ERROR osemgrep is not a valid shim'\necho 'Version: 2026.11.14'\nexit 1\n"
	if err := os.WriteFile(filepath.Join(dir, "fakescan"), []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	res := Resolve(context.Background(), Definition{ID: "fakescan", Binary: "fakescan", VersionArgs: []string{"--version"}}, dir)
	if res.Found || res.Version != "" || !strings.Contains(res.Problem, "mise") {
		t.Fatalf("a mise error must not be read as the tool's version: %+v", res)
	}
}

func TestExplicitPathIsKeptForAToolInstalledByMise(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "mise", "installs", "vale", "3.0.0", "bin", "vale")
	env := withOwnDir(binary, map[string]string{"PATH": "/no-programs"})
	if env["PATH"] != "/no-programs" {
		t.Fatalf("a PATH set by the adapter must be kept, it stops the tool from running programs: %q", env["PATH"])
	}
}

func TestAToolKilledByASignalIsNotClean(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX signal")
	}
	bin := filepath.Join(t.TempDir(), "crash")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nkill -ABRT $$\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	out, err := run(context.Background(), RunContext{Binary: bin, Timeout: 10 * time.Second}, t.TempDir(), nil)
	if err != nil || out.Status != model.ExecFailed {
		t.Fatalf("a crashed tool must not be read as a clean run: %+v %v", out, err)
	}
}
