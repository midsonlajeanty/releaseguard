package engine

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/midsonlajeanty/releaseguard/internal/catalog"
	"github.com/midsonlajeanty/releaseguard/internal/model"
)

func TestAFindingDoesNotMakeAMissingControlExecuted(t *testing.T) {
	for _, state := range []model.State{model.StateNotExecuted, model.StateError} {
		p := &Plan{Audits: []PlannedAudit{{Audit: catalog.Audit{ID: "RG-05"}, Selected: true, Controls: []PlannedControl{
			{Control: catalog.Control{ID: "RG-05.C2", Method: "tool"}, State: state, Reason: "semgrep is missing"},
		}}}}
		f := model.Finding{ControlID: "RG-05.C2", Severity: model.SeverityMedium, Kind: model.KindReview, Status: model.StatusOpen}
		got := auditResults(p, nil, []model.Finding{f}, nil)[0].Controls[0]
		if got.State != state {
			t.Fatalf("a finding must not turn a %s control into %s: a missing tool or review would stop counting as missing evidence", state, got.State)
		}
	}
}

func TestABrokenReviewsFileStopsTheAuditBeforeAnyTool(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, StateDir), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(reviewsPath(root), []byte(`{"reviews":5}`), 0o600); err != nil {
		t.Fatal(err)
	}
	p, err := BuildPlan(context.Background(), Options{Root: root, Permissions: model.Permissions{Network: model.NetworkOff}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Execute(context.Background(), p); err == nil {
		t.Fatal("a reviews.json that does not parse must stop the audit")
	}
	if _, err := os.Stat(filepath.Join(root, StateDir, "runs")); !os.IsNotExist(err) {
		t.Fatalf("the audit must stop before it creates a run or starts a tool: %v", err)
	}
}
