package engine

import (
	"context"
	"net/url"
	"os"
	"regexp"
	"strings"

	"github.com/midsonlajeanty/releaseguard/internal/gitx"
)

var repoSlug = regexp.MustCompile(`^[A-Za-z0-9-]+/[A-Za-z0-9._-]+$`)

// githubRepository returns owner/repo for badge links, never the credentials an origin URL may carry.
func githubRepository(ctx context.Context, root string) string {
	if env := os.Getenv("GITHUB_REPOSITORY"); repoSlug.MatchString(env) {
		return env
	}
	g, ok := gitx.Open(ctx, root)
	if !ok {
		return ""
	}
	remote, ok := g.Run(ctx, "remote", "get-url", "origin")
	if !ok {
		return ""
	}
	if rest, found := strings.CutPrefix(remote, "git@github.com:"); found {
		remote = "ssh://git@github.com/" + rest
	}
	u, err := url.Parse(remote)
	if err != nil || u.Hostname() != "github.com" {
		return ""
	}
	slug := strings.TrimSuffix(strings.Trim(u.Path, "/"), ".git")
	if !repoSlug.MatchString(slug) {
		return ""
	}
	return slug
}
