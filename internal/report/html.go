package report

import (
	"bytes"
	_ "embed"
	"encoding/base64"
	"fmt"
	"html/template"
	"io"
	"strings"

	"github.com/midsonlajeanty/releaseguard/internal/model"
)

//go:embed assets/report.html.tmpl
var htmlTemplate string

type htmlView struct {
	Run         *model.AuditRun
	Counts      map[string]int
	Severities  []string
	NotExecuted []struct {
		Audit   model.AuditResult
		Control model.ControlResult
	}
	Evidence        map[string]model.Evidence
	BadgeURI        string
	CardURI         string
	RelativeSnippet string
	AbsoluteSnippet string
}

var funcs = template.FuncMap{
	"score":    score,
	"decision": decisionLabel,
	"location": location,
	"tools":    toolsOf,
	"lower":    func(v any) string { return strings.ToLower(toString(v)) },
	"pct":      func(f float64) int { return int(f*100 + 0.5) },
	"width": func(v *float64) int {
		if v == nil {
			return 0
		}
		return int(*v + 0.5)
	},
	"executed": func(a model.AuditResult) [2]int {
		r, ap := executedOf(a)
		return [2]int{r, ap}
	},
	"open":    func(f model.Finding) bool { return f.Status.IsOpen() },
	"isNew":   func(f model.Finding) bool { return f.New != nil && *f.New },
	"last":    func(l []string) string { return l[len(l)-1] },
	"short":   func(s string) string { return truncate(s, 16) },
	"seconds": func(ms int64) string { return fmt.Sprintf("%.1fs", float64(ms)/1000) },
}

func toString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case model.Severity:
		return string(t)
	case model.State:
		return string(t)
	case model.Decision:
		return string(t)
	case model.ExecStatus:
		return string(t)
	}
	return ""
}

var tmpl = template.Must(template.New("report").Funcs(funcs).Parse(htmlTemplate))

func HTML(w io.Writer, run *model.AuditRun) error {
	ev := map[string]model.Evidence{}
	for _, e := range run.Evidence {
		ev[e.ID] = e
	}
	view := htmlView{Run: run, Counts: stringCounts(run), Severities: []string{"critical", "high", "medium", "low", "info"}, NotExecuted: notExecuted(run), Evidence: ev}
	var err error
	if view.BadgeURI, err = svgURI(Badge, run); err != nil {
		return err
	}
	if view.CardURI, err = svgURI(Card, run); err != nil {
		return err
	}
	view.RelativeSnippet = badgeSnippet("../../raw/" + badgeBranch)
	if run.Repository != "" {
		view.AbsoluteSnippet = badgeSnippet("https://raw.githubusercontent.com/" + run.Repository + "/" + badgeBranch)
	}
	return tmpl.Execute(w, view)
}

const badgeBranch = "releaseguard-badges"

func badgeSnippet(base string) string {
	return "![ReleaseGuard](" + base + "/badge.svg)\n![ReleaseGuard](" + base + "/card.svg)"
}

// svgURI is set as an image source from the report script, where html/template escapes it as a JavaScript string: no unsafe template type is needed.
func svgURI(render func(io.Writer, *model.AuditRun) error, run *model.AuditRun) (string, error) {
	var b bytes.Buffer
	if err := render(&b, run); err != nil {
		return "", err
	}
	return "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString(b.Bytes()), nil
}

func stringCounts(run *model.AuditRun) map[string]int {
	out := map[string]int{}
	for k, v := range counts(run) {
		out[string(k)] = v
	}
	for _, s := range model.Severities {
		out[string(s)] += 0
	}
	return out
}
