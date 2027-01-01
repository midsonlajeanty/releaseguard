package discovery

import (
	"context"
	"path"
	"strings"

	"github.com/midsonlajeanty/releaseguard/internal/gitx"
)

const maxGitIgnoredOutput = 1 << 20

func gitIgnored(root string) []string {
	ctx := context.Background()
	g, ok := gitx.Open(ctx, root)
	if !ok {
		return nil
	}
	// A root absent from the committed tree gets its ignore rules from elsewhere (a parent repository, an empty index), so they are not trusted to leave files out.
	if _, tracked := g.Run(ctx, "rev-parse", "--verify", "-q", "HEAD:./"); !tracked {
		return nil
	}
	out, err := g.Output(ctx, maxGitIgnoredOutput, "ls-files", "--others", "--ignored", "--exclude-standard", "--directory", "--no-empty-directory", "-z")
	if err != nil {
		return nil
	}
	envs, _ := g.Output(ctx, maxGitIgnoredOutput, "ls-files", "--others", "--ignored", "--exclude-standard", "-z", "--", ":(glob)**/.env", ":(glob)**/.env.*")
	seen := map[string]bool{}
	var paths []string
	for _, entry := range strings.Split(string(out)+"\x00"+string(envs), "\x00") {
		rel := strings.TrimSuffix(entry, "/")
		if rel != "" && !seen[rel] && !InIgnoredDir(rel) && !ignoredDirs[path.Base(rel)] {
			seen[rel] = true
			paths = append(paths, rel)
		}
	}
	return paths
}

func UnderGitIgnored(rel string, dirs []string) bool {
	for _, d := range dirs {
		if rel == d || strings.HasPrefix(rel, d+"/") {
			return true
		}
	}
	return false
}
