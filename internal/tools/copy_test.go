package tools

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCopyProjectSkipsCachesAndStopsWhenCanceled(t *testing.T) {
	from, to := t.TempDir(), t.TempDir()
	for _, rel := range []string{"src/a.go", "vendor/lib.go", "__pycache__/x.pyc"} {
		if err := os.MkdirAll(filepath.Join(from, filepath.Dir(rel)), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(from, rel), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := copyProject(context.Background(), from, to); err != nil {
		t.Fatal(err)
	}
	for rel, want := range map[string]bool{"src/a.go": true, "vendor/lib.go": true, "__pycache__/x.pyc": false} {
		if _, err := os.Stat(filepath.Join(to, rel)); (err == nil) != want {
			t.Errorf("%s copied=%v, want %v", rel, err == nil, want)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := copyProject(ctx, from, t.TempDir()); err == nil {
		t.Fatal("a canceled copy went on")
	}
}

func TestVnuJarNeverRunsTheWrapper(t *testing.T) {
	dir := t.TempDir()
	wrapper := filepath.Join(dir, "vnu-jar.js")
	for name, content := range map[string]string{"vnu-jar.js": "#!/bin/sh\nexit 1\n", "package.json": `{"name":"other"}`} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o700); err != nil { //nolint:gosec // the wrapper must look executable
			t.Fatal(err)
		}
	}
	if _, err := vnuJar(wrapper); err == nil {
		t.Fatal("a vnu command outside the vnu-jar package was accepted")
	}
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"vnu-jar"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := vnuJar(wrapper); err == nil || !strings.Contains(err.Error(), "vnu.jar not found") {
		t.Fatalf("missing jar: %v", err)
	}
	jar := filepath.Join(dir, "build", "dist", "vnu.jar")
	if err := os.MkdirAll(filepath.Dir(jar), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(jar, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := vnuJar(wrapper); err != nil || got != jar {
		t.Fatalf("got %q %v", got, err)
	}
}
