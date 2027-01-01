package report

import (
	"cmp"
	"encoding/xml"
	"fmt"
	"io"
	"strings"

	"github.com/midsonlajeanty/releaseguard/internal/model"
)

const (
	svgFont   = `font-family="Verdana,DejaVu Sans,sans-serif" font-size="11"`
	charWidth = 7
)

func decisionColor(d model.Decision) string {
	switch d {
	case model.DecisionReady:
		return "#2e7d32"
	case model.DecisionReadyConditions:
		return "#b58900"
	case model.DecisionBlocked:
		return "#c62828"
	}
	return "#6e7781"
}

func svgLabel(d model.Decision) string { return cmp.Or(decisionLabel(d), "NO RESULT") }

func esc(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

func textWidth(s string) int { return len([]rune(s))*charWidth + 12 }

func Badge(w io.Writer, run *model.AuditRun) error {
	left, right := "releaseguard", svgLabel(run.Gate.Decision)+" · "+score(run.Score.Overall)+"/100"
	lw, rw := textWidth(left), textWidth(right)
	_, err := fmt.Fprintf(w, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="20" role="img" aria-label="%s: %s">
<rect width="%d" height="20" fill="#555"/><rect x="%d" width="%d" height="20" fill="%s"/>
<g fill="#fff" text-anchor="middle" %s><text x="%d" y="14">%s</text><text x="%d" y="14">%s</text></g>
</svg>
`, lw+rw, esc(left), esc(right), lw, lw, rw, decisionColor(run.Gate.Decision), svgFont, lw/2, esc(left), lw+rw/2, esc(right))
	return err
}

func Card(w io.Writer, run *model.AuditRun) error {
	c := counts(run)
	var sev []string
	for _, s := range model.Severities {
		sev = append(sev, fmt.Sprintf("%s %d", s, c[s]))
	}
	footer := fmt.Sprintf("%s policy · %s · %s · releaseguard %s", run.Profile, run.Revision.String(), run.FinishedAt.UTC().Format("2006-01-02"), run.GuardVersion)
	width := max(360, textWidth(footer)+8)
	label := svgLabel(run.Gate.Decision)
	_, err := fmt.Fprintf(w, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="150" role="img" aria-label="ReleaseGuard %s">
<rect width="%d" height="150" rx="6" fill="#ffffff" stroke="#d0d7de"/>
<g %s fill="#24292f">
<text x="16" y="24" font-weight="bold">ReleaseGuard</text>
<rect x="16" y="34" width="%d" height="22" rx="4" fill="%s"/><text x="24" y="49" fill="#fff" font-weight="bold">%s</text>
<text x="16" y="80" font-size="20" font-weight="bold">%s<tspan font-size="11" font-weight="normal">/100</tspan></text>
<text x="96" y="80">security %s · quality %s · coverage %.0f%%</text>
<text x="16" y="106">open findings: %s</text>
<text x="16" y="134" fill="#57606a" font-size="10">%s</text>
</g>
</svg>
`, width, esc(label), width, svgFont, textWidth(label)+4, decisionColor(run.Gate.Decision), esc(label),
		score(run.Score.Overall), score(run.Score.Security), score(run.Score.Quality), run.Score.Coverage*100,
		esc(strings.Join(sev, " · ")), esc(footer))
	return err
}
