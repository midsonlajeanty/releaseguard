package engine

import (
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
