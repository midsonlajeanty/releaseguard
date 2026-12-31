package native

import (
	"context"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/midsonlajeanty/releaseguard/internal/discovery"
	"github.com/midsonlajeanty/releaseguard/internal/model"
	"github.com/midsonlajeanty/releaseguard/internal/tools"
)

type seo struct{}

func (seo) Definition() tools.Definition {
	return define("rg-seo", "ReleaseGuard static search engine basics", []string{"title", "meta-description", "viewport", "noindex", "robots-txt", "sitemap"}, tools.StatusTested,
		"Reads the head of each page document (a template with an html element; JSX layouts are left out because frameworks set their metadata in code, and so are heads filled by a template include such as a Hugo partial) and looks for robots.txt and a sitemap file or generator, Hugo included. Signals only: an internal tool may not want to be found. Lighthouse checks the rendered page on an authorized target.")
}

func (seo) Applicable(p model.ProjectProfile) (bool, string) {
	return a11y{}.Applicable(p)
}

var (
	seoDocumentExt = map[string]bool{".html": true, ".htm": true, ".php": true, ".erb": true, ".twig": true, ".cshtml": true, ".astro": true, ".hbs": true, ".ejs": true, ".njk": true, ".liquid": true, ".jinja": true, ".j2": true}
	headElement    = regexp.MustCompile(`(?is)<head\b[^>]*>(.*?)</head\s*>`)
	titleElement   = regexp.MustCompile(`(?is)<title\b[^>]*>\s*\S`)
	metaElement    = regexp.MustCompile(`(?is)<meta\b[^>]*>`)
	metaName       = regexp.MustCompile(`(?i)\bname\s*=\s*["']?(description|viewport|robots)\b`)
	noIndex        = regexp.MustCompile(`(?i)\bcontent\s*=\s*["'][^"']*\bnoindex\b`)
	sitemapLine    = regexp.MustCompile(`(?im)^\s*sitemap\s*:`)
	hugoRobots     = regexp.MustCompile(`(?i)"?enableRobotsTXT"?\s*[:=]\s*true`)
	headInclude    = regexp.MustCompile(`\{\{-?\s*(partial|partialCached|template|block)\b|\{%-?\s*(include|block|extends)\b|\{\{>|@(include|yield|stack)\b|<%=?\s*(render|yield)\b|<\?php\s+(include|require)`)
)

func (seo) Run(ctx context.Context, rc tools.RunContext) (tools.Output, error) {
	var out []tools.RawFinding
	add := func(rule, title, rel string, line int, rec string) {
		out = append(out, tools.RawFinding{RuleID: rule, Title: title, Severity: model.SeverityLow, Confidence: model.ConfidenceLow, Kind: model.KindHeuristic,
			Path: rel, Line: line, ControlID: "RG-13.C4", Recommendation: rec, Fingerprint: rule + ":" + rel})
	}
	var documents []string
	seen := map[string]bool{}
	for _, f := range append(rc.Profile.FilesOf(discovery.GroupHTML), rc.Profile.FilesOf(discovery.GroupSource)...) {
		if seoDocumentExt[ext(f)] && !seen[f] && !discovery.InIgnoredDir(f) {
			seen[f] = true
			documents = append(documents, f)
		}
	}
	err := visit(ctx, rc.Root, documents, func(rel string, _ []string, content []byte) {
		loc := headElement.FindSubmatchIndex(content)
		if loc == nil || !htmlTag.Match(content) {
			return
		}
		head, line := content[loc[2]:loc[3]], lineAt(content, loc[0])
		if headInclude.Match(head) {
			return
		}
		names := map[string]bool{}
		for _, meta := range metaElement.FindAll(head, -1) {
			if m := metaName.FindSubmatch(meta); m != nil {
				name := strings.ToLower(string(m[1]))
				names[name] = true
				if name == "robots" && noIndex.Match(meta) {
					add("rg.seo.noindex", "Page asks search engines not to index it", rel, line, "Remove noindex from pages meant to be found; keep it on staging and private pages.")
				}
			}
		}
		if !titleElement.Match(head) {
			add("rg.seo.no-title", "Page document without a title", rel, line, "Give every page a short, unique title element.")
		}
		if !names["description"] {
			add("rg.seo.no-meta-description", "Page document without a meta description", rel, line, "Add <meta name=\"description\"> with a one or two sentence summary of the page.")
		}
		if !names["viewport"] {
			add("rg.seo.no-viewport", "Page document without a viewport meta tag", rel, line, "Add <meta name=\"viewport\" content=\"width=device-width, initial-scale=1\"> so the page fits mobile screens.")
		}
	})
	if err != nil {
		return tools.Output{}, err
	}
	robots, sitemap := false, false
	for _, f := range rc.Profile.FilesOf(discovery.GroupCrawler) {
		if discovery.InIgnoredDir(f) {
			continue
		}
		name := strings.ToLower(path.Base(f))
		if strings.HasPrefix(name, "hugo.") {
			sitemap = true
			robots = robots || hugoRobots.Match(readText(filepath.Join(rc.Root, filepath.FromSlash(f))))
			continue
		}
		robots = robots || strings.HasPrefix(name, "robots.")
		sitemap = sitemap || strings.HasPrefix(name, "sitemap") || name == "robots.txt" && sitemapLine.Match(readText(filepath.Join(rc.Root, filepath.FromSlash(f))))
	}
	if !robots {
		add("rg.seo.no-robots", "No robots.txt or robots generator found", "", 0, "Serve /robots.txt, even a permissive one, and name the sitemap in it.")
	}
	if !sitemap {
		add("rg.seo.no-sitemap", "No sitemap file or sitemap generator found", "", 0, "Publish a sitemap.xml, or generate one with the framework, and list it in robots.txt.")
	}
	return finish("rg-seo", out, nil), nil
}
