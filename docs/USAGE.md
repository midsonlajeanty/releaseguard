# Usage reference

Installation and a quick start are in the [README](https://github.com/midsonlajeanty/releaseguard/blob/main/README.md).

## Commands

| Command | Purpose |
|---|---|
| `init` | Create `releaseguard.yaml` |
| `doctor` | Check environment, configuration and scanners |
| `discover` | Project profile: languages, components, frameworks, traits |
| `plan` | Audits, controls and tools that would run, with reasons for anything skipped |
| `audit [slug...]` | Run audits; `--all`, `--profile`, `--report md,json,html,sarif,junit,badge,card`, `--out`, `--baseline`, `--gate`, `--strict`, `--dry-run`, `--timeout`, `--concurrency`, `--private`, `--exclude`, `--include-ignored` |
| `report` | Render a stored run in another format |
| `findings` | Filter findings by severity, audit, status, new |
| `score` | Scores by domain, coverage, confidence |
| `gate` | Re-evaluate the decision, optionally under another profile; the latest run must match the current revision |
| `fix-plan` | Remediation plan; never changes code |
| `verify` | Compare a new run with a previous one |
| `record` | Record an agent or human review of contextual controls |
| `accept <finding-id>` | Owner decision: add an exception for one finding to `releaseguard.yaml`; `--reason`, `--owner`, `--expires` (default 90 days), `--false-positive` |
| `tools list\|install\|update\|update-db\|uninstall` | Manage scanners and the offline vulnerability database |
| `policy list\|show\|validate` | Profiles and configuration validation |
| `catalog` | Print the audit catalog (Markdown or JSON) |
| `sbom` | CycloneDX or SPDX SBOM through OSV-Scanner |
| `mcp` | Serve typed operations over MCP (stdio) |
| `version` | Version |

Global flags: `-C dir`, `--config file`, `--offline`, `--ci`, `--no-color`, `-q`, `-v`. Audit slugs: `architecture`, `quality`, `ai-integrity`, `dependencies`, `security`, `auth`, `api`, `pentest`, `functional`, `testing`, `database`, `design`, `ux`, `accessibility`, `performance`, `infrastructure`, `reliability`, `observability`, `compliance`, `documentation`.

### Exit codes

| Code | Meaning |
|---|---|
| 0 | Success; with `--gate`, READY (or READY WITH CONDITIONS without `--strict`) |
| 1 | BLOCKED, or `verify` found unresolved findings |
| 2 | Usage error |
| 3 | Configuration error |
| 4 | INCONCLUSIVE |
| 5 | READY WITH CONDITIONS with `--strict` |
| 10 | Internal error |
| 130 | Interrupted |

## Decisions, states and scores

- Control states: `PASS`, `FAIL`, `WARNING`, `SKIPPED`, `NOT_APPLICABLE`, `NOT_EXECUTED`, `ERROR`, `INCONCLUSIVE`.
- Decisions: `READY`, `READY_WITH_CONDITIONS`, `BLOCKED`, `INCONCLUSIVE`. A high score never compensates a blocking finding, and a mandatory control that did not run makes the decision inconclusive (or blocked under the production profiles). This includes mandatory audits left out of an explicit selection such as `releaseguard audit security`. Discovery reads at most 250,000 files; a larger project is reported as truncated and the decision is inconclusive.
- Profiles: `quick`, `standard`, `comprehensive`, `production`, `high-assurance`, `custom` (standard plus repository adjustments, which are reported as relaxations).
- The global score weights six domains: architecture and code quality 20, security 25, functional quality 20, UI, UX and accessibility 15, production and reliability 15, compliance and documentation 5. Domains with no applicable audit are dropped and the remaining weights renormalized. Coverage and confidence are reported separately so that a clean score on few executed controls is visible as such.

Details: [docs/ARCHITECTURE.md](ARCHITECTURE.md) and [docs/AUDIT-CATALOG.md](AUDIT-CATALOG.md).

## Scanners

ReleaseGuard orchestrates scanners; it does not reimplement them. Missing scanners are reported as `NOT_EXECUTED`, never as passed.

```sh
releaseguard doctor                 # what is installed, what is missing
releaseguard tools list             # adapters, licenses, risk level, install hints
releaseguard tools install gitleaks osv-scanner --yes
```

- `tools install` downloads pinned releases over HTTPS from the upstream GitHub release, verifies the SHA-256 recorded in ReleaseGuard before extracting a single declared file, and installs into a user directory. It never runs install scripts and never uses `sudo`.
- Verified builds: Gitleaks, OSV-Scanner, actionlint, Trivy, Hadolint, ShellCheck, Biome, Squawk, Mago, vacuum, oasdiff, KubeLinter, jscpd, lychee, SwiftLint and cargo-deny (no macOS Intel build).
- Installed with their own package managers (`releaseguard doctor` prints the commands): Semgrep, zizmor, Bandit, Lizard, Vulture, yamllint, mypy, Import Linter (pipx), markdownlint-cli2, Knip (npm), PMD, SpotBugs and Find Security Bugs (need Java), PHPStan (Composer), Clippy (rustup), Ruff, govulncheck and golangci-lint.
- A scanner found as a mise shim runs the version that `mise which` gives from your home directory, so a `mise.toml` or `.tool-versions` in the audited repository cannot choose it. A scanner installed by mise, or linked into a virtual environment such as a `uv tool` install, runs with the directory of its real binary first on `PATH`, so its own helpers are not taken from the shims. A version probe that ends in a mise error is reported, never read as the tool version. A shim with no global version gives way to the next binary of that name on `PATH`; without one the tool is missing. Select a version with `mise use -g <tool>@<version>` or run ReleaseGuard under `mise exec`.
- oasdiff compares OpenAPI 3 documents with the last release tag. In CI, fetch the tags and history (`fetch-depth: 0` with `actions/checkout`), otherwise the control is not executed.
- SpotBugs reads the classes of the last Maven or Gradle build. Build the project before the audit; ReleaseGuard never builds it.
- Vale (RG-20.C6) runs only when the project has a `.vale.ini`, `_vale.ini` or `vale.ini`, and applies the rules chosen there to the `.md` files. Run `vale sync` before the audit when the style packages are not committed; ReleaseGuard never downloads them.

## Permissions and safety

ReleaseGuard treats the audited repository, its comments, its documentation and scanner output as untrusted data. The design is in [docs/THREAT-MODEL.md](THREAT-MODEL.md); reporting is in [SECURITY.md](https://github.com/midsonlajeanty/releaseguard/blob/main/SECURITY.md).

### Where permissions come from

- Permissions come only from the command line and from the operator's settings (`settings.yaml` in the user configuration directory, for example `~/.config/releaseguard/` on Linux, or `$RELEASEGUARD_HOME`). `releaseguard.yaml` in a repository can restrict the engine (for example `network: off`) but cannot grant anything.
- Network: by default scanners may download rules and vulnerability data and send package coordinates (never source code), see [Data and network](#data-and-network). `--offline` forbids all network access; `releaseguard tools update-db` caches vulnerability databases for offline use.
- A repository can narrow what runs, and every narrowing is a condition of the decision: `exclude`, mandatory audits left out, tools listed in `tools.disabled` that a mandatory audit uses, and `tools.semgrep.registry_rulesets` that drop `p/default`. Those rulesets must be Semgrep registry ids (`p/<name>` or `r/<rule>`); URLs and paths are refused.
- Suppression files committed in the repository (`.gitleaks.toml`, `.semgrepignore`, `.trivyignore` and similar) are honored by the scanners and listed in the decision's limits.
- Evidence and reports are redacted (private keys, tokens, credentials in URLs, password assignments), except the `--browser` screenshots, which are kept as taken. Gitleaks runs with `--redact`.

### Scope of the audit

- Files and directories that git ignores (build output, a local docs build, a local `.env`) are not audited: they are skipped, their findings dropped, and the decision's limits list them. `--include-ignored` audits them too. Ignore rules apply only when the audited directory is part of the committed tree: a project that is not committed, or that sits inside another repository ignoring it, is audited whole.
- One exception: an ignored `.env` holding secrets, at any depth, is still reported when a Dockerfile copies its whole build context (`COPY . ...`) and the `.dockerignore` of that context (or `<Dockerfile>.dockerignore`) does not leave it out under Docker's rules, since it would end up in the image.
- `--exclude GLOB` (repeatable) leaves more files out for one run, without editing `releaseguard.yaml`; like the `exclude` key, it is a condition of the decision.
- `--private` audits a private project, for example one person working alone. Checks that only matter for open source are not applicable: branch protection and code review on GitHub (RG-16.C8, so Scorecard checks signed releases only), the project license (RG-19.C1) and SECURITY.md. Dependency licenses, signed releases, README and changelog still apply. The flag comes from the command line only, never from the repository, and the decision's limits say that the project was audited as private. `verify` must use the same setting as its baseline.

### Extra inputs

- `--release-files DIR --signer WHO` checks the signatures of the files to publish, for example `--release-files dist --signer "https://github.com/OWNER/REPO/.github/workflows/release.yml@refs/tags/*"`. Anybody can get a valid Sigstore signature, so `--signer` is required. It is read from the command line only, never from the project. `--signer-issuer` names the service that vouches for the signer; it is known for GitHub and GitLab workflows. Sign each file, or one list of SHA-256 checksums that names them all.
- `--github-repo OWNER/NAME` adds OpenSSF Scorecard (RG-04.C11, RG-16.C8): branch protection, code review and signed releases, as GitHub reports them. It needs a read-only token in `GITHUB_AUTH_TOKEN`; a `GITHUB_TOKEN` already in the environment is never used. It reads the repository on GitHub, not the local copy.
- `--coverage FILE` reads a coverage report the tests wrote (RG-10.C9): Cobertura (`pytest --cov --cov-report=xml`, PHPUnit), LCOV (Jest, Vitest, c8), JaCoCo XML or a Go cover profile. It shows the share of lines run by the tests and lists the files that no test runs. A report found in the repository is never read, and a report older than the code is flagged.
- `--image NAME` checks a container image built on this machine with Trivy (RG-04.C12): known vulnerabilities of the packages of its operating system, grouped by package, and a base system that no longer gets fixes. The image is read from the local Docker or Podman, never pulled. Only the vulnerability database is downloaded; `--offline` reuses the last one.
- For npm, Composer and Cargo manifests without a lockfile, the versions a fresh install would pick today are resolved in a temporary copy (no scripts, no plugins, no project npm or Cargo settings) and checked with OSV-Scanner (RG-04.C13). The registries are asked, so this is skipped with `--offline`.

### Project code (`--allow-exec`)

Project code runs only with `--allow-exec`. One flag authorizes all of the following:

- the test suite;
- PHPStan (loads `vendor/autoload.php`), and Deptrac, Psalm and PHP_CodeSniffer (the versions in `vendor`, when the project has a configuration for them); all four need the Composer dependencies installed;
- Clippy (runs build scripts and procedural macros) and cargo-deny (calls cargo, whose project configuration can name programs to run); both need a committed `Cargo.lock`;
- Knip (loads Vite, webpack and similar configuration files), ESLint and Stylelint (the versions in `node_modules`, with the project's configuration); all three need the npm dependencies installed;
- Import Linter (can load contract classes of the project);
- the browser tests of a project with a Playwright configuration (RG-09.C4), with the server that configuration starts. They can reach any address the project wrote in them, even with `--offline`;
- for a Django project, its own `manage.py` (RG-02.C21, RG-05.C7, RG-11.C5): deployment settings, system checks and models changed without a migration. ReleaseGuard uses the Python of the project's `.venv` or `venv`, and the settings named by `DJANGO_SETTINGS_MODULE`, or else a `settings/production.py` or `settings/prod.py` when there is one;
- for a project with mypy settings, its own mypy and plugins, such as django-stubs (RG-02.C22). The plain mypy check ignores those settings, as plugins run code; it cannot tell the fields of a Django model;
- the TypeScript of the project with `--noEmit` on each `tsconfig.json` (RG-02.C23);
- for a Laravel application with its `vendor` directory, `route:cache`, `config:cache` and `view:cache` in a temporary copy, as `php artisan optimize` does at deployment, and `php -l` on each compiled template of the project (RG-16.C9). The `.env` of the project is used;
- a build of each .NET project in a temporary copy with all security rules on (RG-02.C27); compiler and analyzer warnings become findings. NuGet restores packages unless `--offline`.

Mutation tests need `--allow-exec --mutation-tests`: cargo-mutants (about 30 changes per Cargo workspace), the Stryker the project has configured and installed, the PIT its `pom.xml` configures (Maven only) and the mutmut it configures and installs in `.venv` or `venv`. They change a temporary copy of the code and run the tests again each time. Each tool stops after 30 minutes, or after `--timeout`. Reports stay local, even when the project configures the Stryker dashboard.

Scanners that load project configuration are run with configuration loading disabled where the tool allows it, for example golangci-lint with `--no-config`.

### Active testing (`--target`)

- Active testing (RG-08) needs `--target URL` and a confirmation. Targets must resolve to loopback or private addresses, or be listed by the operator in the settings file with a justification and an expiry. Link-local and cloud metadata ranges are always refused. The built-in probe sends at most 20 `GET`, `HEAD` or `OPTIONS` requests, pins the resolved addresses, follows redirects only on the same host and port, logs every request and never reads exposed files beyond a pattern check. Repeat `--target` to check several pages.
- `--fuzz-api` adds contract fuzzing (RG-07.C4): `releaseguard audit api --target http://127.0.0.1:8000/api --fuzz-api`. Schemathesis sends up to 1000 generated `GET` requests per target and compares the answers with the OpenAPI document of the project. The target includes the base path of the API. Use a test environment: some `GET` operations change data or cost money. Without `--auth-header-env`, operations behind a login are reported as not analyzed. The control is not executed when the project holds several OpenAPI documents.
- `--browser` adds rendered page checks (RG-12.C3, RG-12.C4, RG-13.C3, RG-14.C2, RG-14.C4 and RG-15.C3): `releaseguard audit design ux accessibility performance --target http://127.0.0.1:3000/ --browser`. Lighthouse opens each target in a headless Chrome or Chromium, checks accessibility with axe-core, search engine basics and web best practices, and measures a simulated load, at a mobile and a desktop width; a finding seen only at the desktop width says so. ReleaseGuard then opens each page again to run every axe-core rule, WCAG 2.2 included, and to take a full page screenshot at both widths. Content from other hosts or ports is blocked and listed in the report, so a page that takes its styles from a CDN can show false contrast findings. Self-signed certificates are not supported. `CHROME_PATH` selects the browser.
- Screenshots: with `--baseline RUN`, they are compared with those of that earlier run, and a page where more than 0.2% of the pixels changed is reported with an image of the differences; settle an intended change with a triage entry. A page or width that the baseline run lacks, or whose baseline screenshot changed, is listed as not analyzed, which is a condition of the decision. Without `--baseline`, the visual control is not executed and the screenshots can serve as the next baseline. Screenshots are kept unredacted in `evidence/rg-visual/` of the run: do not point `--target` at pages that show secrets or personal data.
- `--crawl` adds OWASP ZAP (RG-08.C2): `releaseguard audit pentest --target http://127.0.0.1:3000 --crawl`. ZAP follows the links of the site, up to 300 `GET` requests per target, and checks each answer with its passive rules, without attacks. A link that deletes or changes data is followed too: use a test environment. Links built by scripts and self-signed certificates are not supported. Needs Java 17 and `zap.sh` on the `PATH`. Alerts that ZAP rates as informational stay in the evidence and are not findings.
- `--load-test` adds k6 (RG-15.C4): `releaseguard audit performance --target http://127.0.0.1:3000/ --load-test`. It sends 20 `GET` requests per second to that exact URL for 30 seconds, and stops early when half of them fail. It shows that a page fails or slows down under a small load, not how much the service can carry. Do not use a service that other people depend on.
- `--auth-header-env NAME` runs the active tests logged in: `RG_LOGIN="Cookie: session=..." releaseguard audit pentest --target http://127.0.0.1:3000 --crawl --auth-header-env RG_LOGIN`. The variable holds one `Authorization` or `Cookie` header. The local gate adds it to each request to the target origin only; the tools never see it, and only the name of the variable is written to the run. Without it, no credentials are sent. The browser checks cannot use it on https targets, as the browser encrypts the page end to end, so pages behind a login need an http address there. Use a test account on a test environment: every generated request and followed link acts as that account.

## Configuration

```yaml
version: 1
profile: production
exclude: [generated/, "**/*.min.js"]
audits:
  exclude: [design]
thresholds:
  max_open: {critical: 0, high: 0, medium: 5}
  min_coverage: 0.6
exceptions:
  - id: RISK-12
    rule_id: golangci.gosec.G304
    justification: Paths come from a fixed allowlist validated at startup.
    owner: platform-team
    expires: 2027-03-31
```

The file is validated strictly (unknown keys are errors). Every exception needs a justification, an owner and an expiry date; expired exceptions stop applying. When several tools report the same line, the merged finding is accepted only if every rule behind it is accepted, or if an exception names its fingerprint (a finding id, or at least 12 characters of the fingerprint). An exception with `false_positive: true` marks the finding `false_positive` (the tool is wrong) instead of `accepted_risk` (the risk is real and accepted). `releaseguard accept <finding-id>` writes an exception for that one finding, keeping the comments of the file; commit it so reviewers see it. Every finding set aside either way, whatever its severity, is a condition of the decision with its count per severity, and stays in the SARIF report (a false positive carries a `suppressions` entry with the exception). Paths under `exclude` and mandatory audits left out are conditions of the decision too. `reports.output` must stay inside the project; use `--out` for another directory. JSON Schema: [schemas/releaseguard.schema.json](https://github.com/midsonlajeanty/releaseguard/blob/main/schemas/releaseguard.schema.json).

## Environment variables

| Variable | Effect |
|---|---|
| `RELEASEGUARD_HOME` | Directory of the operator settings (`settings.yaml`) and of `machine.key`, which seals runs and recorded reviews to this machine |
| `RELEASEGUARD_TOOLS_DIR` | Directory of the tools installed by `releaseguard tools install` |
| `XDG_DATA_HOME` | Base of that directory when `RELEASEGUARD_TOOLS_DIR` is not set (`$XDG_DATA_HOME/releaseguard/tools`) |
| `RELEASEGUARD_CACHE_DIR` | Directory of the scanner caches, for example the offline OSV database |
| `PROGRAMFILES` | On Windows, where Chrome is looked up for Lighthouse when it is not on the `PATH` |

## Reports

Each run is stored under `.releaseguard/runs/<run-id>/`:

- `run.json` (versioned schema) and `run.seal`, which ties the run to this machine;
- `evidence/`: the output of every tool with its SHA-256 hash, redacted before it is written (the `--browser` screenshots excepted). Evidence can contain redacted snippets of the code, so treat the directory as sensitive;
- reports in Markdown, JSON and a self-contained HTML dashboard by default. SARIF 2.1.0 and JUnit are available for CI. `badge` and `card` render the decision as SVG images (decision, scores, coverage, open findings per severity, policy, revision and date, never finding details); the GitHub Action can publish them and set a commit status, see [INSTALL.md](INSTALL.md#badge-summary-card-and-commit-status).

Runs are kept until you delete them: remove old directories under `.releaseguard/runs/` when they are no longer needed.

`.releaseguard/reviews.json` holds the recorded reviews and is the one state file that git tracks. Keep it. A review counts only on the machine that recorded it and only for the revision it was recorded on, since it is sealed with that machine's key: a `reviews.json` committed or shipped with a project attests nothing elsewhere, so CI and teammates record their own reviews. A review recorded on a clean commit stays valid for later commits that change nothing outside `.releaseguard/`, so committing `reviews.json` does not void it; any other commit or file edit voids it. Its text is redacted before it is written, but it names the reviewers (`human:<name>`), so review it before committing.

## Data and network

What ReleaseGuard reads, keeps and sends:

| Data | Where it goes |
|---|---|
| Source code and file contents | Read locally by the scanners. Never sent anywhere. Snippets land, redacted, in the evidence under `.releaseguard/runs/` |
| Package names and versions | api.osv.dev (OSV-Scanner), deps.dev (licenses, RG-19.C3), vuln.go.dev and the Go proxy (govulncheck), and the npm, Packagist and crates.io registries for manifests without a lockfile (RG-04.C13). Off with `--offline` |
| Scanner rules and databases | Semgrep registry (rulesets in `tools.semgrep.registry_rulesets`, `p/default` by default), Trivy vulnerability database and misconfiguration check bundle, Sigstore keys (Cosign), NuGet packages for .NET builds, and, with `--allow-exec` only, the crates of `Cargo.lock` (Clippy, cargo-deny, cargo-mutants) and the Maven dependencies of the project (PIT). Off with `--offline`, which uses the caches filled by `releaseguard tools update-db` |
| Scanner binaries | Downloaded from their GitHub releases by `releaseguard tools install` only, checked against pinned SHA-256 |
| `GITHUB_AUTH_TOKEN` | Read only with `--github-repo` and passed to Scorecard alone, which reads the repository on api.github.com. Never written to the run |
| `--auth-header-env` login header | Read from the environment and added by the local gate to requests to the authorized target only. Only the variable name is written to the run |
| Active test traffic | Only to `--target` addresses that pass the scope check (RG-08) |
| Git data | Commit, branch and tag of the audited project, recorded in `run.json` |
| GitHub repository name | Owner and name from `GITHUB_REPOSITORY` or the `origin` remote (credentials in the URL are dropped), recorded in `run.json` and used in the badge links of the HTML report |
| GitHub Action badges and status | Only with the action inputs `badges` or `status`: the badge and card SVGs (aggregates only) are pushed to a branch of the repository, public on a public repository, and the decision, score and coverage are posted as a commit status |
| Project path | The absolute path of the audited directory, which often contains your user name, recorded in `run.json` and the Markdown report: check it before sharing reports |
| Run seals and `machine.key` | `machine.key` in `RELEASEGUARD_HOME` never leaves the machine; it seals runs (`run.seal`) and recorded reviews so files shipped with a project cannot pass for local results |
| Recorded reviews | `.releaseguard/reviews.json`, redacted, kept in git, with reviewer names |
| `--browser` screenshots | Full page images of each target in `evidence/rg-visual/` of the run, kept unredacted, so they can show personal data or secrets on the page. Kept locally and deleted with the run |

Semgrep metrics, Trivy telemetry, Dart analytics, k6 usage reports and version checks are turned off. Link checks (lychee) never request web links. `network: off` in `releaseguard.yaml` or in the operator settings has the same effect as `--offline`. Run data stays until you delete it.

## Files that could not be analyzed

A scanner that cannot parse a file finds nothing in it. ReleaseGuard lists these files in every report under "Files not fully analyzed". Controls that relied on the scanner are WARNING instead of PASS, and the decision is at best READY WITH CONDITIONS. Fix the file, or add it to `exclude` if it is broken on purpose.

Limits: Semgrep skips files that contain none of the patterns it looks for, so it does not report their syntax errors, and Lizard and jscpd never report syntax errors.

## Troubleshooting

- A control is `NOT_EXECUTED`: its scanner is missing. `releaseguard doctor` lists missing scanners and how to install them; `releaseguard tools install <tool>`, `tools update <tool>` and `tools uninstall <tool>` manage the verified builds.
- A control is `ERROR`: the scanner ran and failed. The executions table of the report gives the reason, and the full output is in `.releaseguard/runs/<run-id>/evidence/`. Run again with `-v` to follow each tool.
- A scanner timed out: raise the limit with `--timeout 20m`, or lower `--concurrency` on a small machine.
- Offline runs fail on vulnerability data: run `releaseguard tools update-db` once with network access, then audit with `--offline`. golangci-lint can still fail offline when it has to download modules (see [docs/SUPPORT-MATRIX.md](SUPPORT-MATRIX.md)).
- A run was interrupted: the decision is `INCONCLUSIVE` and the partial run is kept. Run the audit again; nothing needs to be cleaned up.
- A recorded review is not applied: it was recorded on another machine or for another revision, see [Reports](#reports). Review again. Ignored reviews are listed in the gate limits.
- A command says a run was not made on this machine: runs are sealed with `machine.key` when saved, so a run copied from CI, from another machine or made with 0.5.1 or earlier cannot be read by its id or as the latest run. This applies to every command that reads a stored run (`report`, `findings`, `score`, `gate`, `fix-plan`, `verify`, `accept`, `--baseline`) and to the MCP tools. Run `releaseguard audit` again, or pass the path of its `run.json` (`--run`, or `--baseline`) to read it anyway.

## Dependency licenses

With network access, RG-19.C3 reads the license of each production dependency from deps.dev. Strong copyleft licenses (GPL, AGPL, SSPL and similar) are raised one by one for review, weak copyleft and unidentified licenses are listed together. Development dependencies are ignored when the lockfile marks them. Record an accepted package under `exceptions`. This is not legal advice.

## Measured detection

`go test ./internal/benchmark -run TestFixtures -v` audits six synthetic projects with planted flaws (Python, TypeScript, PHP, Go, Rust, Java). On 2026-12-15 with all scanners installed: 101/101 planted flaws detected offline (network-dependent expectations excluded), 109/109 with network metadata, and 0 of 29 clean probes flagged. A clean probe whose scanner did not run is reported as not checked, never as clean. These fixtures measure regressions, not real-world precision.

## Standards

Audits reference OWASP ASVS, Top 10, API Security Top 10, WSTG and Top 10 for LLM Applications, NIST SSDF, SLSA, OpenSSF, CWE, WCAG 2.2, SARIF, CycloneDX and SPDX for traceability. ReleaseGuard does not certify compliance with any of them and does not reproduce their text.

## Scanner licenses

Scanners keep their own licenses; GPL-licensed tools (Hadolint, ShellCheck, golangci-lint) are run as separate programs and never linked or redistributed. Semgrep registry rules are downloaded at run time under the Semgrep Rules License and are not redistributed. axe-core (MPL-2.0) is bundled unmodified in the binary, with its license in `internal/pentest/axe/`; its digest is checked before each use.
