package report

import (
	"encoding/xml"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/midsonlajeanty/releaseguard/internal/model"
)

func ptr(v float64) *float64 { return &v }

func svgRun(d model.Decision) *model.AuditRun {
	return &model.AuditRun{
		GuardVersion: "0.9.0",
		Profile:      "standard",
		FinishedAt:   time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC),
		Revision:     model.Revision{Commit: "9b6dc4639f59aaaa"},
		Score:        model.Score{Overall: ptr(82.4), Security: ptr(76.2), Quality: ptr(79), Coverage: 0.854},
		Gate:         model.GateResult{Decision: d},
		Findings: []model.Finding{
			{Title: "Leaked key in app/secret.py", Severity: model.SeverityHigh, Status: model.StatusOpen, Location: model.Location{Path: "app/secret.py"}},
			{Title: "x", Severity: model.SeverityLow, Status: model.StatusOpen},
		},
	}
}

func render(t *testing.T, f func(io.Writer, *model.AuditRun) error, run *model.AuditRun) string {
	t.Helper()
	var b strings.Builder
	if err := f(&b, run); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestBadgeShowsDecisionScoreAndColor(t *testing.T) {
	for d, color := range map[model.Decision]string{
		model.DecisionReady: "#2e7d32", model.DecisionReadyConditions: "#b58900",
		model.DecisionInconclusive: "#6e7781", model.DecisionBlocked: "#c62828",
	} {
		out := render(t, Badge, svgRun(d))
		if !strings.Contains(out, strings.ReplaceAll(string(d), "_", " ")) || !strings.Contains(out, "82/100") || !strings.Contains(out, color) {
			t.Errorf("%s badge: %s", d, out)
		}
	}
}

func TestCardShowsAggregatesOnly(t *testing.T) {
	out := render(t, Card, svgRun(model.DecisionReadyConditions))
	for _, want := range []string{"READY WITH CONDITIONS", "82", "76", "79", "85%", "standard", "9b6dc4639f59", "2027-01-01", "0.9.0"} {
		if !strings.Contains(out, want) {
			t.Errorf("card misses %q", want)
		}
	}
	if strings.Contains(out, "Leaked key") || strings.Contains(out, "app/secret.py") {
		t.Fatal("the card must not carry finding titles or paths")
	}
}

func TestSVGWithoutScoreShowsNA(t *testing.T) {
	run := svgRun(model.DecisionInconclusive)
	run.Score.Overall = nil
	for _, f := range []func(io.Writer, *model.AuditRun) error{Badge, Card} {
		if out := render(t, f, run); !strings.Contains(out, "n/a") {
			t.Errorf("missing score must read n/a: %s", out)
		}
	}
}

func TestSVGEscapesText(t *testing.T) {
	run := svgRun(model.DecisionReady)
	run.Profile = `a<b&"c`
	run.Revision.Commit = "x<y"
	for _, f := range []func(io.Writer, *model.AuditRun) error{Badge, Card} {
		out := render(t, f, run)
		if strings.Contains(out, "a<b") || strings.Contains(out, "x<y") {
			t.Fatalf("unescaped text: %s", out)
		}
		dec := xml.NewDecoder(strings.NewReader(out))
		for {
			if _, err := dec.Token(); err != nil {
				if !errors.Is(err, io.EOF) {
					t.Fatalf("invalid XML: %v", err)
				}
				break
			}
		}
	}
}

func TestSVGIsSelfContained(t *testing.T) {
	for _, f := range []func(io.Writer, *model.AuditRun) error{Badge, Card} {
		out := strings.Replace(render(t, f, svgRun(model.DecisionReady)), `xmlns="http://www.w3.org/2000/svg"`, "", 1)
		for _, bad := range []string{"<script", "href=", "xlink", "url(", "http"} {
			if strings.Contains(out, bad) {
				t.Errorf("SVG must be self-contained, found %q", bad)
			}
		}
	}
}

func TestWriteAcceptsBadgeAndCard(t *testing.T) {
	for _, format := range []string{"badge", "card"} {
		var b strings.Builder
		if err := Write(&b, svgRun(model.DecisionReady), format, false); err != nil {
			t.Fatalf("%s: %v", format, err)
		}
	}
	if ext, ok := Extension("badge"); !ok || ext != "badge.svg" {
		t.Fatalf("badge extension = %q", ext)
	}
}

func TestHTMLBadgesWithRepository(t *testing.T) {
	run := svgRun(model.DecisionReady)
	run.Repository = "acme/tool"
	out := render(t, HTML, run)
	for _, want := range []string{
		`id="rg-badge"`,
		"base64,PHN2Zy",
		"on every push to the default branch",
		"![ReleaseGuard](../../raw/releaseguard-badges/badge.svg)",
		"![ReleaseGuard](../../raw/releaseguard-badges/card.svg)",
		"https://raw.githubusercontent.com/acme/tool/releaseguard-badges/badge.svg",
		"Private repositories: not verified",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("HTML report misses %q", want)
		}
	}
}

func TestHTMLBadgesWithoutRepository(t *testing.T) {
	out := render(t, HTML, svgRun(model.DecisionReady))
	if strings.Contains(out, "raw.githubusercontent.com") || !strings.Contains(out, "../../raw/releaseguard-badges/badge.svg") {
		t.Fatal("without a repository only the relative snippet is offered")
	}
}

func TestHTMLBadgesKeepTheScopeSectionWhole(t *testing.T) {
	out := render(t, HTML, svgRun(model.DecisionReady))
	scope := strings.Index(out, "<h2>Scope of this decision</h2>")
	if scope < 0 || !strings.HasPrefix(strings.TrimSpace(out[scope+len("<h2>Scope of this decision</h2>"):]), `<div class="limits">`) {
		t.Fatal("the gate limits must follow the Scope heading directly")
	}
}
