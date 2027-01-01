# Support matrix

Status as of 2027-01-01 (version 0.9.1). "Tested" means an automated test runs the real scanner on planted flaws (`internal/tools`, `internal/benchmark`). "Partial" means some audits apply with known gaps. Nothing here claims complete coverage of a language. Tool details are in [TOOL-REGISTRY.md](TOOL-REGISTRY.md).

## Languages and ecosystems

| Ecosystem | Discovery | Dependency vulnerabilities | Static analysis | Integrity heuristics | Test execution (`--allow-exec`) | Fixture | Status |
|---|---|---|---|---|---|---|---|
| Python (pip, Poetry, Pipenv, uv) | manifests, lockfiles, Flask, Django, FastAPI | OSV-Scanner (lockfile or pinned requirements) | Semgrep bundled rules + registry, Bandit, Ruff, Vulture, mypy; with `--allow-exec`, Import Linter, the checks of Django and the mypy of the project | yes | `pytest -q` | `python-api` | Tested |
| JavaScript / TypeScript (npm, pnpm, yarn, bun) | package.json, lockfiles, React, Next.js, Vue, Express, NestJS and others | OSV-Scanner on the lockfile, else versions resolved today | Semgrep bundled rules + registry, Biome, Knip, ESLint and tsc (`--allow-exec`) | yes | `npm test` or the detected manager | `typescript-express` | Partial: without a lockfile, only the versions resolved today are checked |
| PHP (Composer) | composer.json, composer.lock, Laravel, Symfony | OSV-Scanner, composer.lock, else versions resolved today | Semgrep bundled rules + registry, Mago; PHPStan and the project's own Psalm and PHP_CodeSniffer (`--allow-exec`); Laravel route, config and view caches (`--allow-exec`) | yes | `vendor/bin/pest` or `phpunit` | `php-laravel` | Partial: without a lockfile, only the versions resolved today are checked |
| Go (modules) | go.mod, go.sum, Gin, Echo, Fiber, Chi | OSV-Scanner, govulncheck (reachability) | Semgrep bundled rules, golangci-lint (gosec, errcheck, staticcheck) | yes | `go test ./...` | `go-gin` | Tested |
| Rust (Cargo) | Cargo.toml, Cargo.lock, Axum, Actix, Rocket | OSV-Scanner, Cargo.lock, else versions resolved today | Semgrep bundled rules + registry, Clippy and cargo-deny (`--allow-exec`) | yes | `cargo test` | `rust-axum` | Partial: Clippy and cargo-deny need a lockfile |
| Java / Kotlin (Maven, Gradle) | pom.xml, build.gradle, Spring Boot, Quarkus | OSV-Scanner (pom.xml, Gradle lockfiles) | Semgrep bundled rules + registry, PMD (Java), SpotBugs and Find Security Bugs (Java, compiled classes) | yes | `mvn -q test` or `./gradlew test` | `java-spring` | Partial: no Kotlin linter |
| C# / .NET | *.csproj | OSV-Scanner (packages.lock.json) | Semgrep registry rules, compiler and analyzer warnings (dotnet build, `--allow-exec`) | yes | not detected | none | Experimental |
| Ruby (Bundler) | Gemfile, Gemfile.lock, Rails | OSV-Scanner | Semgrep registry rules, RuboCop (Lint and Security cops) | yes | `bundle exec rake test` | none | Experimental |
| Dart / Flutter | pubspec.yaml | OSV-Scanner (pubspec.lock) | Semgrep registry rules, dart analyze (errors and warnings) | partial | not detected | none | Experimental |
| C, C++ | languages counted | not covered | Semgrep registry rules, Cppcheck | partial | not detected | none | Experimental |
| Swift | languages counted | not covered | Semgrep registry rules, SwiftLint (likely crashes and bugs) | partial | not detected | none | Experimental |
| HTML, CSS | languages counted | not applicable | Stylelint (plain CSS, its bug rules; the project's Stylelint for SCSS and Less with `--allow-exec`), Nu Html Checker (complete HTML documents), static search engine (title, description, robots.txt, sitemap) and accessibility checks | no | not applicable | none | Tested |
| Objective-C | languages counted | not covered | Semgrep registry rules where available | partial | not detected | none | Not supported |

Notes:
- OSV-Scanner checks lockfiles, not manifests (Maven `pom.xml` is the exception). Without a lockfile, `RG-04.C1` is reported `NOT_EXECUTED` and `rg.supply.missing-lockfile` is raised; the dependency risk is not silently treated as clean.
- Semgrep registry rules (`p/default`, or the registry ids set in `tools.semgrep.registry_rulesets`) need network metadata mode. Offline, only ReleaseGuard's bundled rules run.
- golangci-lint needs module sources; offline without a module cache it may report `ERROR`.
- Lizard measures function complexity in every ecosystem above that it parses, including C, C++ and Swift.
- jscpd reports duplicated code in the languages it is configured for, tests excluded.
- govulncheck and dependency licenses need network metadata mode; offline their controls are `NOT_EXECUTED`.

## Infrastructure and CI

| Area | Tools | Status |
|---|---|---|
| Dockerfile | Hadolint, Trivy config, native checks (unpinned base, root user, pipe to shell, env file copied into the image under `.dockerignore` rules) | Tested |
| GitHub Actions | actionlint, zizmor, Semgrep registry rules | Tested |
| Kubernetes manifests | Trivy config, KubeLinter | Tested |
| Helm charts | Trivy config, KubeLinter | Tested with KubeLinter; charts need a `values.yaml` |
| PostgreSQL migrations (`.sql`) | Squawk | Tested; needs PostgreSQL to be detected, and migrations written in application code are not read |
| Terraform | Trivy config | Implemented (no fixture yet) |
| Docker Compose | discovery only | Partial |
| GitLab CI, Jenkins, CircleCI | discovery only; ReleaseGuard templates provided for GitLab and Jenkins | Partial |
| Shell scripts | ShellCheck | Tested |

## Audits by automation level

| Audit | Automated checks | Contextual review needed |
|---|---|---|
| RG-01 Architecture | Biome import cycles (JavaScript, TypeScript); with `--allow-exec`, the rules the project declares for Import Linter (Python) and Deptrac (PHP) | yes |
| RG-02 Code quality | Ruff, Biome, golangci-lint, ShellCheck, Mago, Semgrep, Lizard, jscpd, Vulture, yamllint, mypy, PMD, SpotBugs, RuboCop, dart analyze, Cppcheck, SwiftLint, Stylelint, Nu Html Checker; PHPStan, Clippy, Knip, ESLint, Stylelint of the project, Psalm, PHP_CodeSniffer, Django checks, the mypy of the project, tsc and dotnet build with `--allow-exec` | naming |
| RG-03 AI-generated code integrity | native heuristics | wiring end to end |
| RG-04 Supply chain | OSV-Scanner, govulncheck, lockfiles (else versions resolved today), committed executables, update tool, zizmor; cargo-deny with `--allow-exec`; Cosign with `--release-files`; Scorecard with `--github-repo`; Trivy on a local image with `--image` | provenance, SBOM publication |
| RG-05 Application security | Gitleaks, Semgrep, Bandit, Find Security Bugs, configuration checks; Django deployment checks with `--allow-exec` | injection context |
| RG-06 Authentication and authorization | Semgrep rules | permission matrix, sessions, tenancy |
| RG-07 API | contract presence, vacuum, oasdiff (breaking changes since the last tag), Semgrep, Schemathesis (read operations, with `--target` and `--fuzz-api`) | authorization |
| RG-08 Penetration testing | passive HTTP probe on authorized targets, OWASP ZAP passive rules on the linked pages (with `--target` and `--crawl`) | attacks; pages behind a login only with `--auth-header-env` |
| RG-09 Functional | test suite and Playwright browser tests with `--allow-exec` | business rules |
| RG-10 Tests | test inventory, assertion quality; with `--allow-exec --mutation-tests`, cargo-mutants (Rust) and the project's Stryker (JavaScript, TypeScript), PIT (Java, Maven) and mutmut (Python); with `--coverage`, files no test runs | critical branches, mocks |
| RG-11 Database | Semgrep SQL rules, Squawk; Django migration check with `--allow-exec` | constraints, migrations in application code |
| RG-12 UI design | on an authorized target (`--browser`), Lighthouse best practices and screenshots compared with a `--baseline` run | yes |
| RG-13 UX | static search engine basics, robots.txt and sitemap; Lighthouse search engine checks on an authorized target (`--browser`) | yes |
| RG-14 Accessibility | static markup checks; with `--target` and `--browser`, Lighthouse with axe-core and every axe-core rule | keyboard and screen reader |
| RG-15 Performance | on an authorized target, Lighthouse (`--browser`) and a small k6 load test (`--load-test`) | hotspots, load tests against objectives |
| RG-16 Infrastructure | Hadolint, actionlint, zizmor, Trivy, KubeLinter, configuration checks; Scorecard with `--github-repo` (not with `--private`); Laravel caches with `--allow-exec` | deployment |
| RG-17 Reliability | Semgrep timeout rules | backups, retries |
| RG-18 Observability | native signals | alerting |
| RG-19 Compliance | license presence (not with `--private`), dependency licenses | personal data |
| RG-20 Documentation | native documentation checks (no SECURITY.md check with `--private`), markdownlint, lychee, Vale with the project's own rules | runbooks |

The full list of controls and their methods is in [AUDIT-CATALOG.md](AUDIT-CATALOG.md).

## Platforms

| Platform | Build | Unit tests | Real-scanner tests |
|---|---|---|---|
| Linux | yes; release archives for amd64 and arm64 | yes | amd64 only (developer machine, CI `integration` job) |
| macOS | CI matrix job; release archives for amd64 and arm64 | CI matrix job (`go test -short`) | not run |
| Windows | CI matrix job; release archives for amd64 and arm64 | CI matrix job (`go test -short`) | not run |

On Unix each scanner runs in its own process group, killed as a whole on timeout or cancellation. On Windows only the scanner process itself is killed; child processes it spawned may outlive a timeout (Job Objects are planned).

## Agent hosts

| Host | Artifact | Verified |
|---|---|---|
| Claude Code | `.claude-plugin/`, `skills/`, `commands/*.md`, `agents/`, `.mcp.json` | `claude plugin validate . --strict` passes |
| Codex | `plugin.json`, `.codex-plugin/plugin.json`, `.agents/plugins/marketplace.json`, `mcp.json`, `.mcp.json`, `skills/`, `AGENTS.md` | manifests modeled on openai/plugins examples and checked by `internal/manifests`; not installed in a Codex session (Codex is not installed on the development machine) |
| Gemini CLI | `gemini-extension.json`, `GEMINI.md`, `commands/*.toml` | not installed in a Gemini session |
| Cursor | `.cursor-plugin/plugin.json` (skills, agents, rules, `mcp.json`), `.cursor/rules/releaseguard.mdc` | manifest modeled on cursor/plugins examples and checked by `internal/manifests`; not loaded in Cursor (not installed on the development machine) |
| OpenCode | `.opencode/` | not loaded in OpenCode |
| MCP clients | `releaseguard mcp` | protocol handshake, tool listing and calls covered by tests |
| GitHub Actions | `action.yml` (audit, badges, commit status) | run by this repository's `ci.yml` and `badges.yml` |
