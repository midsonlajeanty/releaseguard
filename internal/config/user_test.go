package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestActiveTargetsExpireAndMatchInAnyCase(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("RELEASEGUARD_HOME", dir)
	day := func(d int) string { return time.Now().AddDate(0, 0, d).Format("2006-01-02") }
	settings := "version: 1\nactive_targets:\n" +
		"  - {host: old.example, justification: j, expires: " + day(-2) + "}\n" +
		"  - {host: today.example, justification: j, expires: " + day(0) + "}\n" +
		"  - {host: Staging.Example.com, justification: j}\n"
	if err := os.WriteFile(filepath.Join(dir, "settings.yaml"), []byte(settings), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := LoadUser()
	if err != nil {
		t.Fatal(err)
	}
	if s.TargetAuthorized("old.example") {
		t.Error("an expired authorization must not allow active tests")
	}
	if !s.TargetAuthorized("today.example") {
		t.Error("an authorization is valid through its expiry day")
	}
	if !s.TargetAuthorized("staging.example.com") {
		t.Error("host names compare in any case, as the target host is lowercased")
	}
}
