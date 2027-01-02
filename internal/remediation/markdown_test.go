package remediation

import (
	"strings"
	"testing"
)

func TestMarkdownDoesNotPassRepositoryHTML(t *testing.T) {
	p := Plan{Tasks: []Task{{ID: "T1", Title: "image '<img src=x.example/p.png>'", Recommendation: "<a href=x>", Findings: []Item{{ID: "RGF-1", Location: "a`b.py:3"}}}}}
	var b strings.Builder
	if err := Markdown(&b, p); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	if strings.Contains(out, "<img") || strings.Contains(out, "<a href") || strings.Contains(out, "a`b") {
		t.Fatalf("repository text must not become HTML or break a code span:\n%s", out)
	}
}
