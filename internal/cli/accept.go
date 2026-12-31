package cli

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/midsonlajeanty/releaseguard/internal/config"
	"github.com/midsonlajeanty/releaseguard/internal/model"
)

const defaultAcceptance = 90 * 24 * time.Hour

func cmdAccept(_ context.Context, a *App, g *globals, args []string) error {
	fs := newFlags("accept")
	ref := fs.String("run", "latest", "run that reported the finding")
	reason := fs.String("reason", "", "why the finding is a false positive or an accepted risk (at least 10 characters)")
	owner := fs.String("owner", "", "person or team answerable for the decision")
	expires := fs.String("expires", "", "last day the exception applies, YYYY-MM-DD (default: in 90 days)")
	falsePositive := fs.Bool("false-positive", false, "the tool is wrong: mark the finding false_positive instead of accepted_risk")
	positional, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(positional) != 1 {
		return usageErr("accept needs one finding id (RGF-...)")
	}
	if len(strings.TrimSpace(*reason)) < 10 || strings.TrimSpace(*owner) == "" {
		return usageErr("accept needs --reason (at least 10 characters) and --owner")
	}
	now := time.Now().UTC()
	if *expires == "" {
		*expires = now.Add(defaultAcceptance).Format(time.DateOnly)
	}
	until, err := time.Parse(time.DateOnly, *expires)
	if err != nil || !until.After(now) {
		return usageErr("--expires must be a future date, as YYYY-MM-DD")
	}
	run, r, err := loadRun(g, *ref)
	if err != nil {
		return err
	}
	var finding *model.Finding
	for i := range run.Findings {
		if run.Findings[i].ID == positional[0] {
			finding = &run.Findings[i]
		}
	}
	if finding == nil {
		return usageErr("no finding %s in run %s", positional[0], run.RunID)
	}
	if !finding.Status.IsOpen() {
		return usageErr("finding %s is already %s", finding.ID, finding.Status)
	}
	path, err := config.Find(r, g.config)
	if errors.Is(err, config.ErrNotFound) {
		path = filepath.Join(r, config.FileName)
	}
	e := model.RiskAcceptance{ID: finding.ID, Fingerprint: finding.Fingerprint, RuleID: finding.RuleID, Justification: strings.TrimSpace(*reason),
		Owner: strings.TrimSpace(*owner), Expires: *expires, FalsePositive: *falsePositive}
	if err := config.AppendException(path, e); err != nil {
		return err
	}
	kind := "accepted risk"
	if *falsePositive {
		kind = "false positive"
	}
	fmt.Fprintf(a.Stdout, "Added exception %s (%s, %s, owner %s, until %s) to %s. It applies from the next audit; commit the file so reviewers see it.\n",
		e.ID, kind, finding.RuleID, e.Owner, e.Expires, path)
	return nil
}
