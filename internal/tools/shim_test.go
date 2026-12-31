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
