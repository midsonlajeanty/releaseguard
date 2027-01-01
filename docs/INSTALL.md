# Install

## The CLI

With Go 1.25 or later:

```sh
go install github.com/midsonlajeanty/releaseguard/cmd/releaseguard@latest
releaseguard doctor
```

Without Go, download a binary from the [releases page](https://github.com/midsonlajeanty/releaseguard/releases). `releaseguard doctor` lists the missing scanners and how to install them; `releaseguard tools install <tool>` installs a verified build.

To upgrade, run `go install` again (`@vX.Y.Z` for a given version) or replace the binary.

### Verify a download

Each release ships `checksums.txt` and its Sigstore signature, made by the release workflow on `main`:

```sh
sha256sum --ignore-missing -c checksums.txt
cosign verify-blob checksums.txt --bundle checksums.txt.sigstore.json \
  --certificate-identity 'https://github.com/midsonlajeanty/releaseguard/.github/workflows/release.yml@refs/heads/main' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

Releases 0.4.2 to 0.4.x were signed before the repository was renamed: use `https://github.com/midsonlajeanty/release-guard/.github/workflows/release.yml@refs/heads/main` as the identity for them.

## Agent plugins

The plugins call `releaseguard`, so install the CLI first.

| Agent | Install |
|---|---|
| Claude Code | `claude plugin marketplace add midsonlajeanty/releaseguard`, then `claude plugin install releaseguard@releaseguard`, then run `/releaseguard:audit` |
| Codex | `codex plugin marketplace add midsonlajeanty/releaseguard`, then `codex plugin add releaseguard@releaseguard` |
| Cursor | `git clone https://github.com/midsonlajeanty/releaseguard ~/.cursor/plugins/local/releaseguard`, then **Developer: Reload Window** |
| Gemini CLI | `gemini extensions install https://github.com/midsonlajeanty/releaseguard` |
| Any MCP client | Run `releaseguard mcp` (stdio) |

In Codex, Cursor and Gemini, ask: "Audit this project with ReleaseGuard".

## CI

GitHub Actions, pinned to a commit:

```yaml
- uses: midsonlajeanty/releaseguard@<commit-sha>
  with:
    profile: standard
```

### Badge, summary card and commit status

The action can set a `releaseguard` commit status (input `status`) and publish a badge and a summary card (input `badges`). Both are off by default because they need write permissions. Give each job only the one it uses, as this repository does in `ci.yml` and `badges.yml`:

```yaml
on:
  push:
    branches: [main]
  pull_request:

jobs:
  releaseguard:
    runs-on: ubuntu-latest
    permissions:
      contents: read
      statuses: write
    steps:
      - uses: actions/checkout@<commit-sha>
        with:
          persist-credentials: false
      - uses: midsonlajeanty/releaseguard@<commit-sha>
        with:
          status: true

  badges:
    if: github.event_name == 'push'
    runs-on: ubuntu-latest
    permissions:
      contents: write
    steps:
      - uses: actions/checkout@<commit-sha>
        with:
          persist-credentials: false
      - uses: midsonlajeanty/releaseguard@<commit-sha>
        with:
          badges: true
```

Status:

- `success` for `READY` and `READY WITH CONDITIONS`; `failure` for `BLOCKED` and `INCONCLUSIVE`, and for `READY WITH CONDITIONS` too when `strict: true`;
- `failure` as well when the audit step fails after writing its report, and `error` when the audit produced no result;
- skipped on pull requests from forks, whose token cannot write statuses.

Badges:

- published only on pushes to the default branch, outside forks, to the `releaseguard-badges` branch (input `badge-branch`, which must not be the default branch), as a single commit force-pushed each time. The push replaces the whole history of that branch, so name a branch used for nothing else;
- they carry only the decision, the scores, the coverage, open findings per severity, the policy, the revision and the date: never finding titles, paths or tool output. On a public repository the branch is public;
- add them to the README (with your branch name if you set `badge-branch`). Public repository: `![ReleaseGuard](https://raw.githubusercontent.com/<owner>/<repo>/releaseguard-badges/badge.svg)` (and `card.svg`). Private repository: `![ReleaseGuard](../../raw/releaseguard-badges/badge.svg)`, a relative link that GitHub serves to people who can read the repository (not verified yet on a private repository).

The HTML report shows both images and the Markdown to copy. Without the action, `releaseguard audit --report badge,card` writes `releaseguard-report.badge.svg` and `releaseguard-report.card.svg`.

Templates for [GitLab CI](https://github.com/midsonlajeanty/releaseguard/blob/main/ci/gitlab/releaseguard.gitlab-ci.yml) and [Jenkins](https://github.com/midsonlajeanty/releaseguard/blob/main/ci/jenkins/Jenkinsfile).

