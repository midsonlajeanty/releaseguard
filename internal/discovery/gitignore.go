package discovery

import (
	"context"
	"path"
	"strings"

	"github.com/midsonlajeanty/releaseguard/internal/gitx"
)

const maxGitIgnoredOutput = 1 << 20

func gitIgnoredDirs(root string) []string {
	ctx := context.Background()
	g, ok := gitx.Open(ctx, root)
	if !ok {
		return nil
	}
	out, err := g.Output(ctx, maxGitIgnoredOutput, "ls-files", "--others", "--ignored", "--exclude-standard", "--directory", "--no-empty-directory", "-z")
	if err != nil {
		return nil
	}
	var dirs []string
	for _, entry := range strings.Split(string(out), "\x00") {
		dir, isDir := strings.CutSuffix(entry, "/")
		if isDir && dir != "" && !InIgnoredDir(dir+"/x") && !ignoredDirs[path.Base(dir)] {
			dirs = append(dirs, dir)
		}
	}
	return dirs
}

func UnderGitIgnored(rel string, dirs []string) bool {
	for _, d := range dirs {
		if rel == d || strings.HasPrefix(rel, d+"/") {
			return true
		}
	}
	return false
}
