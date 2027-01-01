# Contributing

Thank you for helping. Bug reports, documentation, tests and features are all welcome. ReleaseGuard is a security tool: correct and honest results matter more than features.

This project follows the [Code of Conduct](CODE_OF_CONDUCT.md).

## Reporting bugs

Open an [issue](https://github.com/midsonlajeanty/releaseguard/issues/new/choose) with the exact command, its output and `releaseguard version`. For a wrong finding, add the rule id and a minimal file that reproduces it.

For vulnerabilities, follow [SECURITY.md](SECURITY.md) and never open a public issue.

## Setup

Requires [mise](https://mise.jdx.dev), which installs the pinned Go and scanners.

```sh
git clone https://github.com/midsonlajeanty/releaseguard.git
cd releaseguard
mise install                 # pinned Go and scanners from mise.toml
lefthook install             # pre-commit, commit-msg and pre-push hooks
go build ./...
go test -short ./...         # unit tests without real scanners
go test ./...                # includes real-scanner tests (scanners on PATH)
go test ./internal/benchmark -run TestFixtures -v
golangci-lint run ./...
```

## Rules

- Everything in the repository is in English. No em dash or typographic minus anywhere.
- Default to no comments: names and small functions carry meaning. A comment is allowed only for a reason the code cannot show (a third-party pitfall, an external constraint), in one or two lines.
- Conventional commits, one line: `feat: ...`, `fix: ...`, `docs: ...`, `test: ...`, `refactor: ...`, `ci: ...`, `chore: ...`. One coherent change per commit.
- Never weaken a security control, a threshold or a test to make a result pass. Never invent tool output or test results.
- A new adapter is `implemented` until a test runs the real tool on a fixture; then it may be marked `tested`.
- Fixtures contain synthetic flaws only. Do not commit real secrets or real-looking cloud credentials; use generic values.
- Regenerate generated documents when their source changes: `releaseguard catalog > docs/AUDIT-CATALOG.md` and `releaseguard tools list --format md > docs/TOOL-REGISTRY.md`.
- Documentation pages live in `docs/` and are listed in `mkdocs.yml`. Preview the site with `zensical serve` and check it with `zensical build --strict`.

## Pull requests

`main` is protected: changes land through pull requests, and lint, the three test jobs, integration, package, self-audit, semgrep, gitleaks, osv-scanner and zizmor must pass on a branch that is up to date with `main`.

Describe the change, how it was verified (commands and results), and any effect on detection (benchmark numbers before and after). Security-relevant changes (execution, network, permissions, parsing of untrusted input) need a test that exercises the hostile case.

## Continuous integration

- `ci.yml`: lint, tests, integration, package and self-audit. The self-audit runs ReleaseGuard on this repository and sets the `releaseguard` commit status; it has no write access to the repository contents.
- `security.yml`: Semgrep, Gitleaks, OSV-Scanner and zizmor.
- `badges.yml`: on pushes to `main` only, audits again and publishes the badge and summary card to the `releaseguard-badges` branch.
- `docs.yml`: builds the documentation site (`zensical build --strict`) and deploys it to GitHub Pages from `main`.
- `release-please.yml` and `release.yml`: the release, below.

## Releases

1. release-please opens the release pull request with `GITHUB_TOKEN`, which starts no workflow. It gets no checks, so an administrator merges it (admins are not held to the protection).
2. Merging it creates a draft release. CI and the security scans run again on that commit, and only when both pass does the release job build, sign and publish the release, which also creates the tag.
3. The run that creates the draft opens no new release pull request: the draft has no tag yet, so one computed then would span the whole history. The next push to `main` after the release is published opens it from the tag. A push in the few minutes before the tag exists can still open a whole-history one: close it with a comment and delete its branch.

A failed release leaves only a draft with no tag:

- for a transient failure (network, runner), re-run the failed jobs of that release-please run. A re-run uses the original commit, so it never includes a fix;
- for a real defect, delete the draft, fix `main`, and release the next version with `release-as` in `release/config.json`, removed after the release (commits here have no body, so no `Release-As` footer). Do not reuse the version of the deleted draft: `CHANGELOG.md` and `release/.manifest.json` already name it.
