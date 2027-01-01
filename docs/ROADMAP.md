# Roadmap

Ordered by value for release decisions. Items move to IMPLEMENTATION-STATUS.md only when implemented and tested. The full history is in CHANGELOG.md.

## Released

- **0.1 to 0.3**: end-to-end engine, 20 audits, reports (terminal, Markdown, JSON, HTML, SARIF, JUnit), gate, remediation, verification, reviews, MCP, agent integrations, fixture benchmark for six ecosystems, files scanners could not analyze reported.
- **0.4**: static coverage for most ecosystems (Squawk, Mago, vacuum, KubeLinter, jscpd, Vulture, mypy, PMD, SpotBugs, oasdiff, yamllint, markdownlint, lychee, Vale, SwiftLint, Cppcheck, dart analyze, RuboCop), the project's own tools with `--allow-exec`, mutation tests with `--mutation-tests`, runtime checks on an authorized target (Schemathesis, Lighthouse with axe-core, OWASP ZAP, k6, login header), Cosign, Scorecard, coverage reports, container images, dependencies without a lockfile.
- **0.5**: `--private`, a stricter gate (missing mandatory evidence, visible relaxations), hardened reviews and run store, runs and reviews sealed with the machine key.
- **0.6**: Stylelint, Nu Html Checker, static and Lighthouse search engine checks, every axe-core rule, screenshots compared with the baseline run.
- **0.7**: `accept` command, `false_positive` exceptions, `--exclude`, directories ignored by git left out unless `--include-ignored`, workspace lockfiles.
- **0.8**: files ignored by git left out; env files ignored by git but copied into a Docker image reported.
- **0.9**: badge and card SVG formats, badges and commit status from the GitHub Action, run repository field, `.dockerignore` rules, git ignore rules trusted only for a committed root, scanners behind mise shims pinned, every exception shown in the gate, false positives kept as SARIF suppressions.

## Next

- Real-project benchmark: run on a corpus of open-source projects, triage, publish precision per rule.
- Env-in-image check: build contexts other than the Dockerfile's directory, and explicit copies of an env file.
- Visual comparison: bound the screenshot size.
- Browser checks: talk to the browser over a pipe instead of a loopback port.
- `accept`: write `releaseguard.yaml` atomically.
- Release archives: ship the licenses of embedded third-party code (axe-core).
- Schemathesis write operations, on a test environment the operator declares disposable.

## Later

- Incremental mode: scan only files changed since the baseline revision; cache tool results by input hash.
- Resume an interrupted run.
- Windows Job Objects for process tree termination.
- Sigstore verification for tools that publish signatures.
- Signed run attestations (in-toto) for CI provenance.
- Translations of report text through translation files.
