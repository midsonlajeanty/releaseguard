# ReleaseGuard

[![CI](https://github.com/midsonlajeanty/releaseguard/actions/workflows/ci.yml/badge.svg)](https://github.com/midsonlajeanty/releaseguard/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/midsonlajeanty/releaseguard)](https://github.com/midsonlajeanty/releaseguard/releases)
[![License](https://img.shields.io/github/license/midsonlajeanty/releaseguard)](LICENSE)
[![ReleaseGuard](https://raw.githubusercontent.com/midsonlajeanty/releaseguard/releaseguard-badges/badge.svg)](https://github.com/midsonlajeanty/releaseguard/actions/workflows/badges.yml)

Can this revision ship? ReleaseGuard runs open-source scanners on your project, adds the reviews you record, scores the result and returns a decision with its evidence: `READY`, `READY WITH CONDITIONS`, `BLOCKED` or `INCONCLUSIVE`. It works as a CLI, in CI and from coding agents.

This repository audits itself on every push to `main`:

![ReleaseGuard summary of this repository](https://raw.githubusercontent.com/midsonlajeanty/releaseguard/releaseguard-badges/card.svg)

`READY` is not a guarantee: every report lists what was not checked.

## Quick start

```sh
go install github.com/midsonlajeanty/releaseguard/cmd/releaseguard@latest
releaseguard doctor      # which scanners are missing
releaseguard audit       # every applicable audit
releaseguard fix-plan    # what to fix first
releaseguard verify      # confirm the fixes
```

Signed binaries, agent plugins (Claude Code, Codex, Cursor, Gemini, MCP), the GitHub Action with badges and a commit status: [docs/INSTALL.md](docs/INSTALL.md).

## Safe by default

- Source code never leaves the machine. Scanners may send package names and versions to vulnerability databases; `--offline` stops that.
- Project code runs only with `--allow-exec`. Traffic to a running app needs `--target` on an address you are allowed to test.
- Files ignored by git are left out and listed in the report.

## Documentation

- [Usage](docs/USAGE.md): commands, configuration, permissions, data and network, troubleshooting
- [Audit catalog](docs/AUDIT-CATALOG.md), [supported stacks](docs/SUPPORT-MATRIX.md) and [tool registry](docs/TOOL-REGISTRY.md)
- [Architecture](docs/ARCHITECTURE.md), [threat model](docs/THREAT-MODEL.md), [implementation status](docs/IMPLEMENTATION-STATUS.md) and [changelog](CHANGELOG.md)

## Community

[Contributing](CONTRIBUTING.md), [code of conduct](CODE_OF_CONDUCT.md), [support](SUPPORT.md) and [security policy](SECURITY.md). If ReleaseGuard helps you, you can [support its development](https://buymeacoffee.com/midsonlajeanty).

## License

[Apache License 2.0](LICENSE). Copyright 2026 Louis Midson Lajeanty.
