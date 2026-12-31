package tools_test

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/midsonlajeanty/releaseguard/internal/model"
	"github.com/midsonlajeanty/releaseguard/internal/tools"
)

func TestSemgrepDjangoRulesNeedDjango(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in is a shell script")
	}
	root := t.TempDir()
	report := `{"results":[{"check_id":"python.django.security.django-no-csrf-token.django-no-csrf-token","path":"` + filepath.Join(root, "form.html") +
		`","start":{"line":1,"col":1},"end":{"line":1},"extra":{"message":"no csrf","severity":"WARNING","metadata":{}}}],"errors":[]}`
	binary := filepath.Join(t.TempDir(), "semgrep")
	if err := os.WriteFile(binary, []byte("#!/bin/sh\ncat <<'EOF'\n"+report+"\nEOF\n"), 0o700); err != nil { //nolint:gosec // a stand-in the test runs
		t.Fatal(err)
	}
	adapter, _ := tools.NewRegistry(tools.External()...).Get("semgrep")
	for _, c := range []struct {
		frameworks []string
		want       int
	}{{nil, 0}, {[]string{"Django"}, 1}} {
		profile := model.ProjectProfile{Components: []model.Component{{Path: ".", Frameworks: c.frameworks}}}
		out, err := adapter.Run(context.Background(), tools.RunContext{Root: root, Binary: binary, TempDir: t.TempDir(), Timeout: time.Minute, Profile: profile, Permissions: model.Permissions{Network: model.NetworkOff}})
		if err != nil {
			t.Fatal(err)
		}
		if len(out.Findings) != c.want {
			t.Errorf("frameworks %v: %d findings, want %d (%s)", c.frameworks, len(out.Findings), c.want, out.Reason)
		}
	}
}
