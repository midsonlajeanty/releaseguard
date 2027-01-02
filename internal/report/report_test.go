package report

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/midsonlajeanty/releaseguard/internal/model"
)

func TestMarkdownEscapesRepositoryNames(t *testing.T) {
	run := &model.AuditRun{
		Project:    model.ProjectProfile{Components: []model.Component{{Manifest: "a|b`c/package.json", Ecosystem: "npm"}}},
		Evidence:   []model.Evidence{{ID: "EV-x", Path: "evidence/x.json", SHA256: "abc"}},
		Executions: []model.ToolExecution{{Tool: "x", Status: model.ExecOK, EvidenceID: "EV-x", Unanalyzed: []model.FileIssue{{Path: "bad`name.py", Reason: "syntax"}}}},
	}
	var b strings.Builder
	if err := Markdown(&b, run); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "`a\\|b'c/package.json`") {
		t.Fatalf("manifest name not escaped:\n%s", b.String())
	}
	if !strings.Contains(b.String(), "| `bad'name.py` |") {
		t.Fatalf("unanalyzed file name not escaped:\n%s", b.String())
	}
}

func TestSARIFKeepsFalsePositivesAsSuppressed(t *testing.T) {
	run := &model.AuditRun{Findings: []model.Finding{
		{ID: "RGF-1", RuleID: "r1", Title: "set aside", Severity: model.SeverityMedium, Status: model.StatusFalsePositive, StatusReason: "RG-EX-001: fixture (owner sec)"},
		{ID: "RGF-2", RuleID: "r2", Title: "open", Severity: model.SeverityLow, Status: model.StatusOpen},
	}}
	var b strings.Builder
	if err := SARIF(&b, run); err != nil {
		t.Fatal(err)
	}
	var log struct {
		Runs []struct {
			Results []struct {
				RuleID       string `json:"ruleId"`
				Suppressions []struct {
					Kind          string `json:"kind"`
					Justification string `json:"justification"`
				} `json:"suppressions"`
			} `json:"results"`
		} `json:"runs"`
	}
	if err := json.Unmarshal([]byte(b.String()), &log); err != nil {
		t.Fatal(err)
	}
	res := log.Runs[0].Results
	if len(res) != 2 || res[0].RuleID != "r1" || len(res[0].Suppressions) != 1 || res[0].Suppressions[0].Kind != "external" || !strings.Contains(res[0].Suppressions[0].Justification, "RG-EX-001") || len(res[1].Suppressions) != 0 {
		t.Fatalf("a false positive must stay in SARIF with a suppression: %+v", res)
	}
}

func TestMarkdownDoesNotPassRepositoryHTML(t *testing.T) {
	run := &model.AuditRun{Findings: []model.Finding{{ID: "RGF-1", Title: "image '<img src=x.example/p.png>'", Description: "<a href=x>", Severity: model.SeverityMedium, Status: model.StatusOpen, Kind: model.KindDetected}}}
	var b strings.Builder
	if err := Markdown(&b, run); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(b.String(), "<img") || strings.Contains(b.String(), "<a href") {
		t.Fatalf("repository text must not reach the step summary as HTML:\n%s", b.String())
	}
}
